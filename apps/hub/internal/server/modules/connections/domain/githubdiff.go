package domain

import "github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"

// Errors of reading a pull request's diff through the GitHub connection (#445).
var (
	ErrNotConnected = kernel.Conflict("github_not_connected", "this hub has no GitHub connection, so it can't fetch a pull request's diff",
		"An admin connects GitHub (hub admin connections create github …); everything else works without it. Meanwhile an agent can post the diff from a checkout: hub diff post --pr <number>.")
	ErrInvalidPullRequestLink = kernel.Invalid("invalid_pull_request_link", "that is not a pull request",
		"Name one by its GitHub URL (https://github.com/acme/web-app/pull/812), as acme/web-app#812, or as #812 in a thread whose repo is known.")
	ErrPullRequestNotInThread = kernel.Invalid("pull_request_not_in_thread", "this thread doesn't reference that pull request",
		"Only a pull request a message of the thread mentions (its URL or acme/web-app#812), or the one on the thread's agent branch, can be opened here. Mention it in the thread first.")
	ErrGitHubItemNotFound = kernel.NotFound("github_item_not_found", "GitHub shows no such pull request to the hub's App",
		"Check the number, and that the GitHub App is installed on the repo with read access to pull requests.")
	ErrGitHubUnavailable = kernel.Unavailable("github_unavailable", "GitHub could not be reached, or its answer could not be read",
		"Try again in a moment; the hub only reads from GitHub and has changed nothing.")

	// A commit's (#850): the same codes, with words for a commit.
	ErrNotConnectedForCommit = kernel.Conflict("github_not_connected", "this hub has no GitHub connection, so it can't fetch a commit's diff",
		"An admin connects GitHub (hub admin connections create github …); everything else works without it. Meanwhile an agent can post the diff from a checkout: hub diff post --commit <sha>.")
	ErrInvalidCommitLink = kernel.Invalid("invalid_commit_link", "that is not a commit",
		"Name one by its GitHub URL (https://github.com/acme/web-app/commit/4e1c9d2), as acme/web-app@4e1c9d2, or as the sha alone in a thread whose repo is known (7 to 40 hex digits).")
	ErrCommitNotInThread = kernel.Invalid("commit_not_in_thread", "this thread doesn't reference that commit",
		"Only a commit a message of the thread names by its GitHub URL (https://github.com/acme/web-app/commit/4e1c9d2) can be opened here. Link it in the thread first.")
	ErrGitHubCommitNotFound = kernel.NotFound("github_item_not_found", "GitHub shows no such commit to the hub's App",
		"Check the sha (a short one must name a single commit), and that the GitHub App is installed on the repo with read access to its contents.")
)
