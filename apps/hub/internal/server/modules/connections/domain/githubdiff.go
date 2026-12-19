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
)
