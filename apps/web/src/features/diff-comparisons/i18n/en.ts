// English copy of the diff comparisons feature (#849). Merged into the app bundle in app/i18n.ts.
export const en = {
	"actions.diff.compareWith": "Compare with an earlier version",
	"actions.diff.compare": "Compare with this earlier version",

	"diffComparisons.compareWith": "Compare with",
	"diffComparisons.compareWithVersion": "Compare with {version}",
	"diffComparisons.picker": "Earlier versions",
	"diffComparisons.picker.close": "Close",
	"diffComparisons.noCommit": "no commit",
	"diffComparisons.laterNoCommit": "{version} has no commit",
	"diffComparisons.showing": "showing",
	"diffComparisons.version": "v{number}",
	"diffComparisons.range": "{from} → {to}",
	"diffComparisons.changes": "Changes",

	"diffComparisons.title": "Changes since {version}",
	"diffComparisons.titleUnknown": "Changes since an earlier version",
	"diffComparisons.note": "Comments stay on their versions: open {version} to read or write them.",
	"diffComparisons.noteUnknown":
		"Comments stay on their versions: open the later version to read or write them.",
	"diffComparisons.back": "Show {version} in full",
	"diffComparisons.backUnknown": "Show the later version in full",

	"diffComparisons.openConnections": "Open connections",
	"diffComparisons.retry": "Try again",
	"diffComparisons.copy": "Copy",
	"diffComparisons.copied": "Copied",
	"diffComparisons.copyCommand": "Copy the command",
	"diffComparisons.problem": "The comparison",

	// The problems a comparison can raise; the hub's hint goes under each.
	"problem.invalid_comparison": "Those aren't two different versions of this diff.",
	"problem.comparison_needs_commits": "A version has no commit to compare.",
	"problem.comparison_not_available": "The hub can't compare these versions.",
	"problem.comparison_history_rewritten":
		"History was rewritten between these versions (a force-push or a rebase).",
} as const;
