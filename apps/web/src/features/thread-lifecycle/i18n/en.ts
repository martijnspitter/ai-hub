// English copy of the thread-lifecycle feature (closing and archiving a thread). Merged into the app bundle in app/i18n.ts.
export const en = {
	"actions.thread.closeThread": "Close the thread (it is done)",
	"actions.thread.archive": "Archive the thread (put it away)",
	"actions.thread.closeSelected": "Close the selected thread",
	"actions.thread.archiveSelected": "Archive the selected thread",
	"actions.thread.confirmClose": "Close or archive anyway",
	"actions.thread.keepOpen": "Keep the thread as it is",
	"actions.thread.confirmShown": "Hand the confirmation to the thread",
	"threadLifecycle.archive": "Archive thread",
	"threadLifecycle.archive.hint":
		"Put the thread away: it leaves the channel's list, and a new message brings it back (Shift+E)",
	"threadLifecycle.confirm.label": "Open questions",
	"threadLifecycle.confirm.close.one":
		"{count} question for you is still open: answer it, or close anyway",
	"threadLifecycle.confirm.close.other":
		"{count} questions for you are still open: answer them, or close anyway",
	"threadLifecycle.confirm.archive.one":
		"{count} question for you is still open: answer it, or archive anyway",
	"threadLifecycle.confirm.archive.other":
		"{count} questions for you are still open: answer them, or archive anyway",
	"threadLifecycle.closeAnyway": "Close anyway",
	"threadLifecycle.archiveAnyway": "Archive anyway",
	"threadLifecycle.keepOpen": "Keep it open",
	"threadLifecycle.view.placeholder": "Close anyway, or keep it open",
	"threadLifecycle.view.empty": "Nothing waits for a confirmation.",
	"threadLifecycle.view.loading": "Loading…",
	"threadLifecycle.view.failed": "The confirmation couldn't be shown.",
	"threadLifecycle.detail.label": "What is still open",
} as const;
