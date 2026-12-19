// English copy of anchored comments (#444). Merged into the app bundle in app/i18n.ts.
export const en = {
	"actions.diff.comment": "Comment on the selected line",
	"actions.diff.askAgent": "Ask my agent about this",
	"actions.diff.postComment": "Send the comment, without asking an agent",
	"actions.diff.cancelComment": "Give up the comment",
	"actions.search.askAgent": "Ask my agent about this",

	"anchored.hunk": "Hunk {hunk}",
	"anchored.line": "Line {line}",
	"anchored.lines": "Lines {first}–{last}",
	"anchored.oldSide": "{label} (before)",

	"anchored.box.title": "{place} of {path}",
	"anchored.box.field": "Your comment",
	"anchored.box.placeholder":
		"Ask a question or leave a comment. Nothing to say? Your agent will explain the line.",
	"anchored.box.ask": "Ask my agent about this",
	"anchored.box.sending": "Sending…",
	"anchored.box.comment": "Comment",
	"anchored.box.cancel": "Cancel",
	"anchored.box.error": "{title} {hint}",

	"problem.invalid_anchor": "That place can't be commented on.",
	"problem.anchor_diff_not_found": "That diff doesn't exist any more, or you can't read it.",
	"problem.anchor_path_not_in_diff": "That file is not in the diff.",
	"problem.anchor_line_not_in_diff": "The diff doesn't show that line.",
	"problem.anchor_hunk_not_in_diff": "The diff doesn't have that hunk.",
	"problem.anchor_file_collapsed":
		"That file is collapsed in the diff: it keeps no lines to point at.",
	"problem.comment_empty": "A comment needs words.",
	"problem.unknown_recipient": "There is nobody with that handle.",
	"problem.invalid_subject": "That is not something to comment on.",

	"anchored.thread.label": "Comments on {place}",
	"anchored.agent": "agent",
	"anchored.version": "v{number}",
	"anchored.older.one": "{count} comment on {version}",
	"anchored.older.other": "{count} comments on {version}",
	"anchored.outdated.title": "Outdated · {count}",
	"anchored.outdated.where": "{path} · {version}",
	"anchored.outdated.open": "Open where it was made",

	"anchored.quote.label": "Quote from {path}, {place}",
	"anchored.quote.open": "Open in the diff",
	"anchored.quote.more": "The quote is cut short.",
	"anchored.quote.withheld": "Some rows are not shown: they hold what a message may not.",
	"anchored.quote.withheldRow": "(not shown)",
} as const;
