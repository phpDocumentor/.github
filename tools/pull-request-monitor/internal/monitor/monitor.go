package monitor

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/phpDocumentor/pull-request-monitor/internal/config"
	"github.com/phpDocumentor/pull-request-monitor/internal/github"
	"github.com/phpDocumentor/pull-request-monitor/internal/state"
)

type GitHub interface {
	ListOpenPullRequests(context.Context, string, string) ([]github.PullRequest, error)
	CompareBranches(context.Context, string, string, string, string) (github.Comparison, error)
	HasRecentRebaseRequest(context.Context, string, string, int, time.Time) (bool, error)
	RequestRebase(context.Context, string, string, int) error
}

type Monitor struct {
	client GitHub
	store  *state.Store
	config config.Config
	logger *slog.Logger
}

func New(client GitHub, store *state.Store, cfg config.Config, logger *slog.Logger) *Monitor {
	return &Monitor{client: client, store: store, config: cfg, logger: logger}
}

func (m *Monitor) Run(ctx context.Context, once bool) error {
	interval, _ := time.ParseDuration(m.config.PollInterval)
	for {
		m.scan(ctx)
		if once {
			return nil
		}
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
}

func (m *Monitor) scan(ctx context.Context) {
	for _, repository := range m.config.Repositories {
		if !repository.IsEnabled() {
			continue
		}
		name := repository.Owner + "/" + repository.Name
		pullRequests, err := m.client.ListOpenPullRequests(ctx, repository.Owner, repository.Name)
		if err != nil {
			m.logger.Error("failed to list pull requests", "repository", name, "error", err)
			continue
		}
		for _, pullRequest := range pullRequests {
			if err := m.process(ctx, repository, pullRequest); err != nil {
				m.logger.Error("failed to process pull request", "repository", name, "pull_request", pullRequest.Number, "error", err)
			}
		}
		m.logger.Info("repository scanned", "repository", name, "pull_requests", len(pullRequests))
	}
}

func (m *Monitor) process(ctx context.Context, repository config.Repository, pullRequest github.PullRequest) error {
	if pullRequest.User.Login != "dependabot[bot]" || pullRequest.Draft {
		return nil
	}
	comparison, err := m.client.CompareBranches(ctx, repository.Owner, repository.Name, pullRequest.Base.Ref, pullRequest.Head.Ref)
	if err != nil {
		return err
	}
	if comparison.BehindBy == 0 {
		return nil
	}
	name := repository.Owner + "/" + repository.Name
	cooldown, _ := time.ParseDuration(m.config.RebaseRequestCooldown)
	now := time.Now().UTC()
	lastRequest, err := m.store.LastRequest(name, pullRequest.Number)
	if err != nil {
		return err
	}
	if !lastRequest.IsZero() && now.Sub(lastRequest) < cooldown {
		m.logger.Info("rebase request is within cooldown", "repository", name, "pull_request", pullRequest.Number, "behind_by", comparison.BehindBy)
		return nil
	}
	if recent, err := m.client.HasRecentRebaseRequest(ctx, repository.Owner, repository.Name, pullRequest.Number, now.Add(-cooldown)); err != nil {
		return err
	} else if recent {
		return m.store.RecordRequest(name, pullRequest.Number, pullRequest.Head.SHA, now)
	}
	if m.config.DryRun {
		m.logger.Info("would request dependabot rebase", "repository", name, "pull_request", pullRequest.Number, "behind_by", comparison.BehindBy)
		return nil
	}
	if err := m.client.RequestRebase(ctx, repository.Owner, repository.Name, pullRequest.Number); err != nil {
		return fmt.Errorf("request rebase: %w", err)
	}
	if err := m.store.RecordRequest(name, pullRequest.Number, pullRequest.Head.SHA, now); err != nil {
		return err
	}
	m.logger.Info("requested dependabot rebase", "repository", name, "pull_request", pullRequest.Number, "behind_by", comparison.BehindBy)
	return nil
}
