// English copy of the pull request diffs feature (#445). Merged into the app bundle in app/i18n.ts.
export const en = {
	"actions.pullRequest.viewDiff": "View the diff of this pull request",
	"pullRequestDiffs.viewDiff": "View diff",

	// The problems "View diff" can raise; the hub's hint goes under each.
	"problem.github_not_connected": "GitHub isn't connected to this hub.",
	"problem.pull_request_not_in_thread": "This thread doesn't reference that pull request.",
	"problem.invalid_pull_request_link": "That isn't a pull request.",
	"problem.github_item_not_found": "GitHub doesn't show that pull request to this hub.",
	"problem.github_unavailable": "GitHub can't be reached right now. Try again in a moment.",
} as const;
