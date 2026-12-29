package monitor

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/phpDocumentor/pull-request-monitor/internal/config"
	"github.com/phpDocumentor/pull-request-monitor/internal/github"
	"github.com/phpDocumentor/pull-request-monitor/internal/state"
)

type fakeGitHub struct {
	pullRequests []github.PullRequest
	behindBy     int
	comments     bool
	requests     int
}

func (f *fakeGitHub) ListOpenPullRequests(context.Context, string, string) ([]github.PullRequest, error) {
	return f.pullRequests, nil
}

func (f *fakeGitHub) CompareBranches(context.Context, string, string, string, string) (github.Comparison, error) {
	return github.Comparison{BehindBy: f.behindBy}, nil
}

func (f *fakeGitHub) GetCheckStatus(context.Context, string, string, string) (github.CheckStatus, error) {
	return github.CheckStatus{Status: "passing"}, nil
}

func (f *fakeGitHub) HasRecentRebaseRequest(context.Context, string, string, int, time.Time) (bool, error) {
	return f.comments, nil
}

func (f *fakeGitHub) RequestRebase(context.Context, string, string, int) error {
	f.requests++
	return nil
}

func TestMonitorRequestsRebaseOnceDuringCooldown(t *testing.T) {
	store, err := state.Open(t.TempDir() + "/monitor.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	pullRequest := github.PullRequest{Number: 7}
	pullRequest.User.Login = "dependabot[bot]"
	pullRequest.Base.Ref = "main"
	pullRequest.Head.Ref = "dependabot/go.mod"
	fake := &fakeGitHub{pullRequests: []github.PullRequest{pullRequest}, behindBy: 2}
	cfg := config.Config{
		PollInterval:          "1h",
		RebaseRequestCooldown: "24h",
		DatabasePath:          ":memory:",
		Repositories:          []config.Repository{{Owner: "acme", Name: "project"}},
	}
	monitor := New(fake, store, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))

	if err := monitor.Run(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	if err := monitor.Run(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	if fake.requests != 1 {
		t.Fatalf("expected one rebase request, got %d", fake.requests)
	}
}

func TestMonitorDryRunDoesNotRequestRebase(t *testing.T) {
	store, err := state.Open(t.TempDir() + "/monitor.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	pullRequest := github.PullRequest{Number: 8}
	pullRequest.User.Login = "dependabot[bot]"
	fake := &fakeGitHub{pullRequests: []github.PullRequest{pullRequest}, behindBy: 1}
	cfg := config.Config{
		PollInterval:          "1h",
		RebaseRequestCooldown: "24h",
		DryRun:                true,
		Repositories:          []config.Repository{{Owner: "acme", Name: "project"}},
	}
	monitor := New(fake, store, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))

	if err := monitor.Run(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	if fake.requests != 0 {
		t.Fatalf("expected no rebase request in dry-run mode, got %d", fake.requests)
	}
}

func TestMonitorIgnoresNonDependabotAndCurrentPullRequests(t *testing.T) {
	store, err := state.Open(t.TempDir() + "/monitor.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	normal := github.PullRequest{Number: 9}
	normal.User.Login = "octocat"
	current := github.PullRequest{Number: 10}
	current.User.Login = "dependabot[bot]"
	fake := &fakeGitHub{pullRequests: []github.PullRequest{normal, current}, behindBy: 0}
	cfg := config.Config{PollInterval: "1h", RebaseRequestCooldown: "24h", Repositories: []config.Repository{{Owner: "acme", Name: "project"}}}
	monitor := New(fake, store, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))

	if err := monitor.Run(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	if fake.requests != 0 {
		t.Fatalf("expected no rebase request, got %d", fake.requests)
	}
}
