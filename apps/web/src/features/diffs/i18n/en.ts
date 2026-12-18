// English copy of the diffs feature (#443, ADR-0036). Merged into the app bundle in app/i18n.ts.
export const en = {
	"actions.diff.nextFile": "Go to the next file",
	"actions.diff.previousFile": "Go to the previous file",
	"actions.diff.nextHunk": "Go to the next change",
	"actions.diff.previousHunk": "Go to the previous change",
	"actions.diff.toggleMode": "Switch between unified and split",
	"actions.diff.markViewed": "Mark the file as viewed, or not",
	"actions.diff.fullWidth": "Open the diff at full width",
	"actions.diff.open": "Open the diff",
	"actions.diff.close": "Close the diff",

	"diffs.status.added": "Added",
	"diffs.status.modified": "Modified",
	"diffs.status.deleted": "Deleted",
	"diffs.status.renamed": "Renamed",
	"diffs.renamedFrom": "renamed from {path}",

	"diffs.source.pr": "pull request",
	"diffs.source.commit": "commit",
	"diffs.source.worktree": "worktree",
	"diffs.source.range": "range",
	"diffs.source.other": "diff",
	"diffs.uncommitted": "(uncommitted)",

	"diffs.version": "v{number}",
	"diffs.versionOf": "v{number} of {count}",
	"diffs.versions": "Versions",
	"diffs.stats": "{files} files · +{additions} −{deletions}",

	"diffs.collapsed.lock": "Lock file",
	"diffs.collapsed.generated": "Generated file",
	"diffs.collapsed.binary": "Binary file",
	"diffs.collapsed.large": "Large file",
	"diffs.collapsed.excluded": "Excluded by its author",
	"diffs.collapsed.other": "Not shown",
	"diffs.collapsed.lines": "{count} lines not shown",
	"diffs.collapsed.note": "{reason} · {detail}",

	"diffs.viewed.mark": "Mark {path} as viewed",
	"diffs.viewed.unmark": "Unmark {path} as viewed",
	"diffs.viewed.count": "Viewed {done}/{total}",
	"diffs.viewed.badge": "Viewed",

	"diffs.mode.label": "Layout",
	"diffs.mode.unified": "Unified",
	"diffs.mode.split": "Split",
	"diffs.mode.noRoomPanel": "Split needs the full width: showing unified.",
	"diffs.mode.noRoomNarrow": "Split needs a wider screen: showing unified.",

	"diffs.tree.label": "Files",
	"diffs.tree.files": "Files · {count}",
	"diffs.tree.collapsed": "Collapsed · {count}",
	"diffs.switcher.label": "Jump to a file",
	"diffs.switcher.collapsed": "+{count} collapsed",

	"diffs.panel.label": "Diff",
	"diffs.panel.title": "Diff",
	"diffs.panel.close": "Close the diff",
	"diffs.page.label": "Diff",
	"diffs.stream": "Changed files",
	"diffs.back": "Thread",
	"diffs.fullWidth": "Full width",
	"diffs.loading": "Loading the diff…",

	"diffs.failed.notFound":
		"This diff isn't there, or it belongs to a thread you can't see. Open it from the message that carries it.",
	"diffs.failed.contentMissing":
		"This diff's content is gone from the hub. Ask its author to send it again.",
	"diffs.failed.withdrawn": "Its author withdrew this diff.",
	"diffs.failed.notADiff": "This isn't a diff. Open a diff from the message that carries it.",
	"diffs.failed.other": "Couldn't load this diff.",
} as const;
