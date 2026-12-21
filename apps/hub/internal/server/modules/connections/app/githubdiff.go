package app

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/references"
)

// The GitHub connection as a source of diffs (#445, docs/design/diff-view.md §3, source B). connections owns the access (the App's
// credentials, which pull requests a thread references); the artifacts module turns what GitHub answers into a diff and keeps it. Read-only:
// nothing is written to GitHub (ADR-0037 decision 5).

// MaxDiffFiles is how many files of a pull request the hub fetches: the most a diff lists.
const MaxDiffFiles = 500

// PullRequestOfLink says which pull request a link names in a thread, and that the thread references it (ADR-0037 decision 3: the thread is
// the visibility, and only what it references can be opened). The caller has checked that the caller may read the thread. link is a GitHub
// URL, owner/repo#12, or #12 (taking the thread's repo, when it has one). It needs no connection: the references are the hub's own.
func (s *Service) PullRequestOfLink(ctx context.Context, threadID, link string) (repo string, number int, err error) {
	var threadRepo string
	if s.threads != nil {
		repos, err := s.threads.ThreadRepos(ctx, []string{threadID})
		if err != nil {
			return "", 0, err
		}
		threadRepo = references.ThreadRepo(repos[threadID])
	}
	ref, ok := pullRequestOf(strings.TrimSpace(link), threadRepo)
	if !ok {
		return "", 0, domain.ErrInvalidPullRequestLink
	}
	key := strings.ToLower(ref.Repo)
	referenced, err := s.q.ThreadReferencesPullRequest(ctx, store.ThreadReferencesPullRequestParams{
		Thread: threadID, Key: key, Num: int64(ref.Number), BareOk: strings.EqualFold(threadRepo, ref.Repo), Branch: AgentBranch(threadID),
	})
	if err != nil {
		return "", 0, err
	}
	if !referenced {
		return "", 0, domain.ErrPullRequestNotInThread
	}
	return ref.Repo, ref.Number, nil
}

// pullRequestOf reads a pull request out of a link: a whole GitHub URL, or owner/repo#12 or #12 written alone. An issue's URL is not one.
func pullRequestOf(link, threadRepo string) (references.Reference, bool) {
	if ref, ok := references.OfURL(link); ok {
		return ref, ref.Kind != references.KindIssue // owner/repo#12 is a pull request or an issue: GitHub says which
	}
	if refs := references.Extract(link, threadRepo); len(refs) == 1 && (link == refs[0].Label || link == "#"+strconv.Itoa(refs[0].Number)) {
		return refs[0], true
	}
	return references.Reference{}, false
}

// PullRequestFiles reads a pull request and its files through the org's GitHub App: GitHub's own answers, a JSON object and a JSON array
// (the first MaxDiffFiles files). No connection is domain.ErrNotConnected; a pull request GitHub doesn't show to the App is
// domain.ErrGitHubItemNotFound; a GitHub that can't be reached is domain.ErrGitHubUnavailable.
func (s *Service) PullRequestFiles(ctx context.Context, repo string, number int) (pullRequest, files []byte, err error) {
	token, err := s.readToken(ctx)
	if err != nil {
		return nil, nil, err
	}
	_, pullRequest, found, err := s.github.Item(ctx, token, repo, int64(number), references.KindPullRequest)
	if err != nil {
		s.logger.WarnContext(ctx, "fetching a pull request failed", "repo", repo, "number", number, "reason", err.Error())
		return nil, nil, domain.ErrGitHubUnavailable
	}
	if !found {
		return nil, nil, domain.ErrGitHubItemNotFound
	}
	files, found, err = s.github.PullRequestFiles(ctx, token, repo, int64(number), MaxDiffFiles)
	if err != nil {
		s.logger.WarnContext(ctx, "fetching the files of a pull request failed", "repo", repo, "number", number, "reason", err.Error())
		return nil, nil, domain.ErrGitHubUnavailable
	}
	if !found {
		return nil, nil, domain.ErrGitHubItemNotFound
	}
	return pullRequest, files, nil
}

// CommitOfLink says which commit a link names in a thread, and that the thread references it (#850; ADR-0037 decision 3: the thread is the
// visibility, and only what it references can be opened). link is a GitHub commit URL, owner/repo@sha, or a bare sha (taking the thread's
// repo, when it has one). The sha is returned as the link has it, lower case: 7 to 40 characters. It needs no connection: the references are
// the hub's own. The caller has checked that the caller may read the thread.
func (s *Service) CommitOfLink(ctx context.Context, threadID, link string) (repo, sha string, err error) {
	var threadRepo string
	if s.threads != nil {
		repos, err := s.threads.ThreadRepos(ctx, []string{threadID})
		if err != nil {
			return "", "", err
		}
		threadRepo = references.ThreadRepo(repos[threadID])
	}
	ref, ok := references.ParseTypedCommit(link, threadRepo)
	if !ok {
		return "", "", domain.ErrInvalidCommitLink
	}
	referenced, err := s.q.ThreadReferencesCommit(ctx, store.ThreadReferencesCommitParams{Thread: threadID, Key: strings.ToLower(ref.Repo), Sha: ref.SHA})
	if err != nil {
		return "", "", err
	}
	if !referenced {
		return "", "", domain.ErrCommitNotInThread
	}
	return ref.Repo, ref.SHA, nil
}

// CommitFiles reads a commit and its files through the org's GitHub App: GitHub's own answers, a JSON object (the commit without its files) and a
// JSON array (the first MaxDiffFiles files), and how many files the commit has in all. No connection is domain.ErrNotConnectedForCommit; a commit
// GitHub doesn't show to the App is domain.ErrGitHubCommitNotFound; a GitHub that can't be reached is domain.ErrGitHubUnavailable.
func (s *Service) CommitFiles(ctx context.Context, repo, sha string) (commit, files []byte, total int, err error) {
	token, err := s.readToken(ctx)
	if errors.Is(err, domain.ErrNotConnected) {
		return nil, nil, 0, domain.ErrNotConnectedForCommit
	}
	if err != nil {
		return nil, nil, 0, err
	}
	commit, files, total, found, err := s.github.CommitFiles(ctx, token, repo, sha, MaxDiffFiles)
	if err != nil {
		s.logger.WarnContext(ctx, "fetching a commit failed", "repo", repo, "sha", sha, "reason", err.Error())
		return nil, nil, 0, domain.ErrGitHubUnavailable
	}
	if !found {
		return nil, nil, 0, domain.ErrGitHubCommitNotFound
	}
	return commit, files, total, nil
}

// readToken is an installation token of the org's GitHub App for a read: domain.ErrNotConnected when the org has no connection,
// domain.ErrGitHubUnavailable when GitHub gives none.
func (s *Service) readToken(ctx context.Context) (InstallationToken, error) {
	conn, err := s.q.ActiveConnectionOfKind(ctx, domain.KindGitHub)
	if errors.Is(err, pgx.ErrNoRows) {
		return InstallationToken{}, domain.ErrNotConnected
	}
	if err != nil {
		return InstallationToken{}, err
	}
	key, err := s.secret(ctx, conn.ID, secretPrivateKey)
	if err != nil {
		return InstallationToken{}, err
	}
	token, err := s.github.InstallationToken(ctx, GitHubCredentials{AppID: conn.AppID, InstallationID: conn.InstallationID, PrivateKey: key})
	if err != nil {
		s.logger.WarnContext(ctx, "reading from GitHub: no installation token", "reason", err.Error())
		return InstallationToken{}, domain.ErrGitHubUnavailable
	}
	return token, nil
}

// CompareCommits reads a pull request and GitHub's compare of two commits of its repo through the org's GitHub App (#849: what changed between two
// versions of the pull request's diff): GitHub's own answers, a JSON object each, the compare's `files` being the first MaxDiffFiles+1 (one more than
// the diff lists, so the diff can say that some aren't). The pull request is read first, so one the App can't see is domain.ErrGitHubItemNotFound; a
// commit GitHub no longer has (a force-push dropped it) is a nil comparison and no error. No connection is domain.ErrNotConnected, a GitHub that can't
// be reached domain.ErrGitHubUnavailable.
func (s *Service) CompareCommits(ctx context.Context, repo string, number int, base, head string) (pullRequest, comparison []byte, err error) {
	token, err := s.readToken(ctx)
	if err != nil {
		return nil, nil, err
	}
	_, pullRequest, found, err := s.github.Item(ctx, token, repo, int64(number), references.KindPullRequest)
	if err != nil {
		s.logger.WarnContext(ctx, "fetching a pull request failed", "repo", repo, "number", number, "reason", err.Error())
		return nil, nil, domain.ErrGitHubUnavailable
	}
	if !found {
		return nil, nil, domain.ErrGitHubItemNotFound
	}
	comparison, found, err = s.github.Compare(ctx, token, repo, base, head, MaxDiffFiles+1)
	if err != nil {
		s.logger.WarnContext(ctx, "comparing two commits failed", "repo", repo, "number", number, "reason", err.Error())
		return nil, nil, domain.ErrGitHubUnavailable
	}
	if !found {
		return pullRequest, nil, nil
	}
	return pullRequest, comparison, nil
}
