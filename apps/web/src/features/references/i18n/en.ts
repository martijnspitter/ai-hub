// English copy of the references feature (the Overview's pull requests and issues). Merged into the app bundle in app/i18n.ts.
export const en = {
	"overview.references.kind.pull_request": "Pull request",
	"overview.references.kind.issue": "Issue",
	"overview.references.kind.either": "Pull request or issue",
	"overview.references.state.open": "Open",
	"overview.references.state.draft": "Draft",
	"overview.references.state.merged": "Merged",
	"overview.references.state.closed": "Closed",
	"overview.references.state.unknown": "State unknown",
	"overview.references.author": "Opened by {name}",
	"overview.references.reviewers": "Review asked of {names}",
	"overview.references.separator": " · ",
	"overview.references.linkedBy.message": "Linked in a message",
	"overview.references.linkedBy.branch": "Linked by its branch",
	"overview.references.withheld": "withheld: secret detected",
	"overview.references.noLiveEvents": "No live events",
	"overview.references.noLiveEvents.hint":
		"GitHub sends nothing to this hub, so the states are fetched every few minutes.",
} as const;
