package app

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/store"
	connectionsevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/events"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// The GitHub connection as a source of diffs (docs/design/diff-view.md §3, source B; #445). The hub reads a pull request's files through
// the org's GitHub App (connections holds the credentials and says which pull requests a thread references) and keeps them as a `diff`
// artifact, authored by the hub. A thread opens a pull request's diff on demand (OpenPullRequestDiff, `get_pull_request_diff`): nothing
// is posted for a link in a message. A push adds a version to every thread that holds one (PullRequestVersions, a reactor): the hub
// only reads GitHub and writes nothing back (ADR-0006, #420).

// PullRequestRef is a pull request of a repo.
type PullRequestRef struct {
	Repo   string // acme/web-app
	Number int
}

// PullRequestFetch is what GitHub answered for a pull request: its description and the JSON array of its files, as the API gives them.
type PullRequestFetch struct {
	PullRequest []byte
	Files       []byte
}

// GitHub is the GitHub connection as a source of diffs; connections implements it (through an adapter that wires the two modules).
// Its errors are typed (kernel.Error): a link that is no pull request, one the thread doesn't reference, no connection, a pull request
// GitHub doesn't show, a GitHub that can't be reached.
type GitHub interface {
	// ResolvePullRequest says which pull request link is (a URL, owner/repo#12, or #12), which the thread must reference.
	ResolvePullRequest(ctx context.Context, threadID, link string) (PullRequestRef, error)
	// FetchPullRequest reads the pull request and its files through the org's GitHub App.
	FetchPullRequest(ctx context.Context, ref PullRequestRef) (PullRequestFetch, error)
	// CompareCommits reads the pull request and GitHub's compare of two of its commits (#849). Comparison is nil when GitHub no longer has a commit.
	CompareCommits(ctx context.Context, ref PullRequestRef, base, head string) (ComparisonFetch, error)
}

// ComparisonFetch is what GitHub answered for a compare of two commits of a pull request: the pull request as the API gives it and the comparison
// (a JSON object with `status` and `files`); Comparison is nil when GitHub doesn't have a commit (a force-push dropped it).
type ComparisonFetch struct {
	PullRequest []byte
	Comparison  []byte
}

// githubDiffCommand is the operation the hub's own writes of a fetched diff are recorded under.
const githubDiffCommand = "get_pull_request_diff"

// OpenPullRequestDiff is a pull request's diff as the thread that ref belongs to keeps it, for a who may read the thread: the stored one,
// the newest version, when the thread has one (nothing is fetched), else the hub fetches it from GitHub, stores it and returns it.
// A pull request the thread doesn't reference is refused, so this is no way to read every repo the App can see.
func (s *Service) OpenPullRequestDiff(ctx context.Context, a auth.Actor, ref, link string) (Detail, error) {
	threadID, scope, err := s.place(ctx, a, ref)
	if err != nil {
		return Detail{}, err
	}
	if s.github == nil {
		return Detail{}, kernel.Conflict("github_not_connected", "this hub has no GitHub connection", "An admin connects GitHub; until then post the diff from a checkout: hub diff post --pr <n>.")
	}
	pr, err := s.github.ResolvePullRequest(ctx, threadID, link)
	if err != nil {
		return Detail{}, err
	}
	source := domain.SourceKey(pr.Repo, pr.Number)
	if stored, err := s.q.LatestOfSource(ctx, store.LatestOfSourceParams{ThreadID: threadID, Source: source}); err == nil {
		return s.detailOf(ctx, stored.ID)
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return Detail{}, err
	}
	gd, err := s.fetchPullRequestDiff(ctx, pr)
	if err != nil {
		return Detail{}, err
	}
	id, err := s.keepFetched(ctx, threadID, scope, gd, ruleOpen)
	if err != nil {
		return Detail{}, err
	}
	return s.detailOf(ctx, id)
}

// fetchPullRequestDiff reads a pull request and builds its diff: the secret guard per file, then the whole document through the checks of
// any diff. Whatever GitHub gave that the checks refuse is an answer the hub can't use (github_unavailable), never a partial diff.
func (s *Service) fetchPullRequestDiff(ctx context.Context, pr PullRequestRef) (domain.GitHubDiff, error) {
	fetched, err := s.github.FetchPullRequest(ctx, pr)
	if err != nil {
		return domain.GitHubDiff{}, err
	}
	pull, err := domain.ParseGitHubPullRequest(fetched.PullRequest)
	if err != nil {
		return domain.GitHubDiff{}, err
	}
	files, err := domain.ParseGitHubFiles(fetched.Files)
	if err != nil {
		return domain.GitHubDiff{}, err
	}
	return domain.BuildPullRequestDiff(pull, files, scanDiff), nil
}

// keepFetched checks a fetched diff like any other and keeps it, as the hub. scope is empty for a thread the caller didn't name (a push).
func (s *Service) keepFetched(ctx context.Context, threadID, scope string, gd domain.GitHubDiff, r rule) (string, error) {
	return s.keepFetchedAs(ctx, gd, write{threadID: threadID, scope: scope, rule: r})
}

// keepFetchedAs is keepFetched for a write that has more to say (the comparison of two versions, #849): w has where it goes (threadID, scope) and
// how it relates to what the thread holds; the diff's name, content and withheld files are filled in here.
func (s *Service) keepFetchedAs(ctx context.Context, gd domain.GitHubDiff, w write) (string, error) {
	name, _, err := domain.CheckRequest(domain.KindDiff, gd.Name, "")
	if err != nil {
		return "", domain.ErrGitHubAnswer
	}
	raw, err := marshalDiff(gd.Content)
	if err != nil {
		return "", err
	}
	content, err := checkContent(domain.KindDiff, raw, name, "")
	if err != nil {
		s.logger.Warn("a diff fetched from GitHub does not pass the checks of a diff", "thread", w.threadID, "source", gd.Content.Source.Repo, "error", err.Error())
		return "", domain.ErrGitHubAnswer
	}
	w.kind, w.name, w.content, w.withheld = domain.KindDiff, name, content, gd.Withheld
	w.source, w.revision = sourceOf(content)
	return s.keep(ctx, eventstore.Command{ActorID: eventstore.SystemActor, Operation: githubDiffCommand}, w)
}

// PullRequestVersions is the reactor that adds a version to the diffs of a pull request when GitHub tells the hub of a push to it
// (`pull_request` `synchronize`): in every thread that holds a diff of it whose head is not the push's, a new diff that supersedes the
// newest. It fetches once for all of them. Side effects only in reactors (ADR-0015): it reads GitHub, after the commit, and is
// idempotent (a thread already at the head, or a delivery replayed, adds nothing).
type PullRequestVersions struct{ s *Service }

var _ eventstore.Reactor = PullRequestVersions{}

// PullRequestVersions returns the reactor.
func (s *Service) PullRequestVersions() PullRequestVersions { return PullRequestVersions{s: s} }

// Name implements eventstore.Reactor.
func (PullRequestVersions) Name() string { return "artifacts.pull_request_versions" }

// Handle implements eventstore.Reactor. A GitHub that can't be asked fails the event (it is tried again, then dead-lettered, #495).
func (r PullRequestVersions) Handle(ctx context.Context, e eventstore.Recorded) error {
	s := r.s
	if e.Type != connectionsevents.TypeEventReceived || s.github == nil {
		return nil
	}
	var recv connectionsevents.EventReceived
	if err := e.Decode(&recv); err != nil {
		return err
	}
	if recv.Source != "github" || recv.Event != "pull_request" || recv.Action != "synchronize" || recv.Number < 1 || recv.Repository == "" {
		return nil
	}
	source := domain.SourceKey(recv.Repository, int(recv.Number))
	threads, err := s.q.ThreadsOfSource(ctx, source)
	if err != nil {
		return err
	}
	var behind []string
	for _, thread := range threads {
		latest, err := s.q.LatestOfSource(ctx, store.LatestOfSourceParams{ThreadID: thread, Source: source})
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		if recv.HeadSHA == "" || latest.Revision != recv.HeadSHA {
			behind = append(behind, thread)
		}
	}
	if len(behind) == 0 {
		return nil
	}
	gd, err := s.fetchPullRequestDiff(ctx, PullRequestRef{Repo: recv.Repository, Number: int(recv.Number)})
	var ke *kernel.Error
	if errors.As(err, &ke) && ke.Kind != kernel.KindUnavailable {
		// No connection any more, the pull request is gone or not shown to the App: nothing to add, and nothing a retry would change.
		s.logger.InfoContext(ctx, "a push to a pull request adds no version", "source", source, "code", ke.Code)
		return nil
	}
	if err != nil {
		return err
	}
	for _, thread := range behind {
		if _, err := s.keepFetched(ctx, thread, "", gd, ruleVersion); err != nil {
			return err
		}
	}
	return nil
}

// marshalDiff is a diff content as the JSON the checks read.
func marshalDiff(d domain.DiffContent) (string, error) {
	b, err := json.Marshal(d)
	return string(b), err
}
