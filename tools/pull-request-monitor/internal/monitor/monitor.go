package monitor

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/phpDocumentor/pull-request-monitor/internal/config"
	"github.com/phpDocumentor/pull-request-monitor/internal/github"
	"github.com/phpDocumentor/pull-request-monitor/internal/state"
)

type GitHub interface {
	ListOpenPullRequests(context.Context, string, string) ([]github.PullRequest, error)
	CompareBranches(context.Context, string, string, string, string) (github.Comparison, error)
	GetCheckStatus(context.Context, string, string, string) (github.CheckStatus, error)
	HasRecentRebaseRequest(context.Context, string, string, int, time.Time) (bool, error)
	RequestRebase(context.Context, string, string, int) error
}

type Monitor struct {
	client   GitHub
	store    *state.Store
	config   config.Config
	logger   *slog.Logger
	mutex    sync.RWMutex
	overview []RepositoryOverview
}

type RepositoryOverview struct {
	Name         string
	PullRequests []PullRequestOverview
	Error        string
}

type PullRequestOverview struct {
	Number  int
	Title   string
	HTMLURL string
	Author  string
	Base    string
	Head    string
	Draft   bool
	Checks  string
}

func New(client GitHub, store *state.Store, cfg config.Config, logger *slog.Logger) *Monitor {
	return &Monitor{client: client, store: store, config: cfg, logger: logger}
}

func (m *Monitor) Overview() []RepositoryOverview {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	result := make([]RepositoryOverview, len(m.overview))
	for index, repository := range m.overview {
		result[index] = repository
		result[index].PullRequests = append([]PullRequestOverview(nil), repository.PullRequests...)
	}
	return result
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
			m.updateOverview(RepositoryOverview{Name: name, Error: err.Error()})
			m.logger.Error("failed to list pull requests", "repository", name, "error", err)
			continue
		}
		overview := RepositoryOverview{Name: name, PullRequests: make([]PullRequestOverview, 0, len(pullRequests))}
		for _, pullRequest := range pullRequests {
			if pullRequest.User.Login != "dependabot[bot]" {
				continue
			}
			checks, err := m.client.GetCheckStatus(ctx, repository.Owner, repository.Name, pullRequest.Head.SHA)
			if err != nil {
				checks.Status = "unknown"
				m.logger.Warn("failed to get check status", "repository", name, "pull_request", pullRequest.Number, "error", err)
			}
			overview.PullRequests = append(overview.PullRequests, PullRequestOverview{
				Number: pullRequest.Number, Title: pullRequest.Title, HTMLURL: pullRequest.HTMLURL,
				Author: pullRequest.User.Login, Base: pullRequest.Base.Ref, Head: pullRequest.Head.Ref, Draft: pullRequest.Draft, Checks: checks.Status,
			})
		}
		m.updateOverview(overview)
		for _, pullRequest := range pullRequests {
			if err := m.process(ctx, repository, pullRequest); err != nil {
				m.logger.Error("failed to process pull request", "repository", name, "pull_request", pullRequest.Number, "error", err)
			}
		}
		m.logger.Info("repository scanned", "repository", name, "pull_requests", len(pullRequests))
	}
}

func (m *Monitor) updateOverview(overview RepositoryOverview) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	for index, current := range m.overview {
		if current.Name == overview.Name {
			m.overview[index] = overview
			return
		}
	}
	m.overview = append(m.overview, overview)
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
