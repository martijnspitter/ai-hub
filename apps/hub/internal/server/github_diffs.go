package server

import (
	"context"

	artifactsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/app"
	connectionsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/app"
)

// githubDiffs is the GitHub connection as artifacts' source of diffs (#445): connections says which pull request a link is and that the
// thread references it, and reads it through the org's GitHub App; artifacts keeps what it answers. The two modules know each other only
// through this port.
type githubDiffs struct{ connections *connectionsapp.Service }

var _ artifactsapp.GitHub = githubDiffs{}

func (g githubDiffs) ResolvePullRequest(ctx context.Context, threadID, link string) (artifactsapp.PullRequestRef, error) {
	repo, number, err := g.connections.PullRequestOfLink(ctx, threadID, link)
	return artifactsapp.PullRequestRef{Repo: repo, Number: number}, err
}

func (g githubDiffs) FetchPullRequest(ctx context.Context, ref artifactsapp.PullRequestRef) (artifactsapp.PullRequestFetch, error) {
	pr, files, err := g.connections.PullRequestFiles(ctx, ref.Repo, ref.Number)
	return artifactsapp.PullRequestFetch{PullRequest: pr, Files: files}, err
}

func (g githubDiffs) ResolveCommit(ctx context.Context, threadID, link string) (artifactsapp.CommitRef, error) {
	repo, sha, err := g.connections.CommitOfLink(ctx, threadID, link)
	return artifactsapp.CommitRef{Repo: repo, SHA: sha}, err
}

func (g githubDiffs) FetchCommit(ctx context.Context, ref artifactsapp.CommitRef) (artifactsapp.CommitFetch, error) {
	commit, files, total, err := g.connections.CommitFiles(ctx, ref.Repo, ref.SHA)
	return artifactsapp.CommitFetch{Commit: commit, Files: files, Total: total}, err
}

func (g githubDiffs) CompareCommits(ctx context.Context, ref artifactsapp.PullRequestRef, base, head string) (artifactsapp.ComparisonFetch, error) {
	pr, comparison, err := g.connections.CompareCommits(ctx, ref.Repo, ref.Number, base, head)
	return artifactsapp.ComparisonFetch{PullRequest: pr, Comparison: comparison}, err
}
