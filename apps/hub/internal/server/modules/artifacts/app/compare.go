package app

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strconv"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/blobstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// CompareVersions is what changed in a diff between two of its versions ("compare with v1", #849): fromID the earlier version, toID the later one.
// The hub has no checkout (ADR-0006), so it asks the source for the change between the two head commits: for a pull request, GitHub's compare through the
// org's GitHub App, read-only. The answer is a `diff` like any other, authored by the hub, kept **once per pair** in no version chain, and returned
// as it is kept the next time anyone who may read the thread asks: nothing is fetched twice. It is not a message and moves no version.
//
// Why there may be none is typed, never a half diff: the two are not versions of one diff in this thread (ErrInvalidComparison), a version has no commit
// (ErrCompareNeedsCommits), the versions did not come from a pull request (comparison_not_available), no GitHub connection (github_not_connected), history
// was rewritten (ErrCompareHistoryRewritten), GitHub can't be reached (github_unavailable, nothing kept). A comparison is of the thread's own diffs and
// of a pull request the thread references, so it is no way to read what the thread doesn't hold.
func (s *Service) CompareVersions(ctx context.Context, a auth.Actor, toID, fromID string) (Detail, error) {
	to, err := s.readable(ctx, a, toID)
	if err != nil {
		return Detail{}, err
	}
	from, err := s.readable(ctx, a, fromID)
	if err != nil {
		return Detail{}, err
	}
	scope, labelOf, err := s.versionsOf(ctx, a, from, to)
	if err != nil {
		return Detail{}, err
	}
	if from.WithdrawnAt != nil || to.WithdrawnAt != nil {
		return Detail{}, domain.ErrWithdrawn
	}
	if kept, err := s.q.ComparisonOf(ctx, store.ComparisonOfParams{CompareFrom: &from.ID, CompareTo: &to.ID}); err == nil {
		return s.detailOf(ctx, kept.ID)
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return Detail{}, err
	}
	plan, err := s.planCompare(ctx, from, to)
	if err != nil {
		return Detail{}, err
	}
	if s.github == nil {
		return Detail{}, kernel.Conflict("github_not_connected", "this hub has no GitHub connection", "An admin connects GitHub; until then post the change from a checkout: hub diff post --range <from head>..<to head>.")
	}
	// The thread must reference the pull request (ADR-0037 decision 3): a diff's content names a repo and a number, but anyone who may post
	// to the thread could have written those, so they are not what lets the App read it.
	pr, err := s.github.ResolvePullRequest(ctx, to.ThreadID, plan.Repo+"#"+strconv.Itoa(plan.PR))
	if err != nil {
		return Detail{}, err
	}
	gd, err := s.fetchComparisonDiff(ctx, pr, plan, labelOf(from.ID))
	if err != nil {
		return Detail{}, err
	}
	id, err := s.keepFetchedAs(ctx, githubDiffCommand, gd, write{
		threadID: to.ThreadID, scope: scope, compareFrom: from.ID, compareTo: to.ID, withheldSource: domain.SourceKey(pr.Repo, pr.Number),
	})
	if err != nil {
		return Detail{}, err
	}
	return s.detailOf(ctx, id)
}

// versionsOf checks that from and to are two different versions of one diff of one thread, from the earlier, and says the scope of the thread's
// events and how a version is called ("v1": its place in the chain, oldest first).
func (s *Service) versionsOf(ctx context.Context, a auth.Actor, from, to store.Artifact) (scope string, label func(id string) string, err error) {
	if from.ThreadID != to.ThreadID || from.ID == to.ID || from.Kind != domain.KindDiff || to.Kind != domain.KindDiff || to.CompareFrom != nil || from.CompareFrom != nil {
		return "", nil, domain.ErrInvalidComparison
	}
	chain, err := s.q.ArtifactChain(ctx, to.ID)
	if err != nil {
		return "", nil, err
	}
	index := func(id string) int { return slices.IndexFunc(chain, func(r store.Artifact) bool { return r.ID == id }) }
	if i, j := index(from.ID), index(to.ID); i < 0 || j < 0 || i >= j {
		return "", nil, domain.ErrInvalidComparison
	}
	if _, scope, err = s.place(ctx, a, to.ThreadID); err != nil {
		return "", nil, err
	}
	return scope, func(id string) string { return "v" + strconv.Itoa(index(id)+1) }, nil
}

// planCompare reads the content of both versions and says what to ask the source (domain.PlanCompare).
func (s *Service) planCompare(ctx context.Context, from, to store.Artifact) (domain.ComparePlan, error) {
	fromContent, err := s.diffContent(ctx, from)
	if err != nil {
		return domain.ComparePlan{}, err
	}
	toContent, err := s.diffContent(ctx, to)
	if err != nil {
		return domain.ComparePlan{}, err
	}
	return domain.PlanCompare(fromContent, toContent)
}

// diffContent reads the stored content of a diff artifact.
func (s *Service) diffContent(ctx context.Context, row store.Artifact) (domain.DiffContent, error) {
	body, _, err := s.blobs.Open(ctx, row.Sha256)
	if errors.Is(err, blobstore.ErrNotFound) {
		s.logger.WarnContext(ctx, "a diff's content is missing from the data directory", "artifact", row.ID, "sha256", row.Sha256)
		return domain.DiffContent{}, domain.ErrContentMissing
	}
	if err != nil {
		return domain.DiffContent{}, err
	}
	defer func() { _ = body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(body, domain.MaxDiffBytes+1))
	if err != nil {
		return domain.DiffContent{}, err
	}
	var content domain.DiffContent
	if err := json.Unmarshal(raw, &content); err != nil {
		return domain.DiffContent{}, err
	}
	return content, nil
}

// fetchComparisonDiff asks GitHub for the change between the plan's two commits of a pull request and builds the diff: the secret guard per file,
// as for a pull request's diff. A later head that does not descend from the earlier one is history rewritten, whatever else GitHub says.
func (s *Service) fetchComparisonDiff(ctx context.Context, pr PullRequestRef, plan domain.ComparePlan, label string) (domain.GitHubDiff, error) {
	fetched, err := s.github.CompareCommits(ctx, pr, plan.FromSHA, plan.ToSHA)
	if err != nil {
		return domain.GitHubDiff{}, err
	}
	if fetched.Comparison == nil {
		return domain.GitHubDiff{}, domain.ErrCompareHistoryRewritten
	}
	pull, err := domain.ParseGitHubPullRequest(fetched.PullRequest)
	if err != nil {
		return domain.GitHubDiff{}, err
	}
	comparison, err := domain.ParseGitHubComparison(fetched.Comparison)
	if err != nil {
		return domain.GitHubDiff{}, err
	}
	if !comparison.Followed() {
		return domain.GitHubDiff{}, domain.ErrCompareHistoryRewritten
	}
	return domain.BuildComparisonDiff(pull, plan, label, comparison.Files, scanDiff), nil
}
