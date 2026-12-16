// English copy of the scheduled-list feature (#309). Merged into the app bundle in app/i18n.ts.
export const en = {
	"scheduled.title": "Scheduled",
	"scheduled.description":
		"Messages you wrote now and the hub sends later, as you. Only you see them.",
	"scheduled.descriptionCount":
		"{count}: written now, sent by the hub at the time shown, as you. Only you see them.",
	"scheduled.loading": "Loading your scheduled messages…",
	"scheduled.failed": "Couldn't load your scheduled messages.",
	"scheduled.empty": "Nothing scheduled.",
	"scheduled.empty.hint":
		"Write a message and choose Send later in its composer to have the hub send it at a time you pick, up to 30 days ahead.",
	"scheduled.edit": "Edit",
	"scheduled.reschedule": "Reschedule",
	"scheduled.sendNow": "Send now",
	"scheduled.cancel": "Cancel",
	"scheduled.row.newThread": "New thread",
	"scheduled.row.thread": "A thread",
	"scheduled.row.when": "{when} · {relative}",
	"scheduled.cancelFailed": "Cancel and erase the text",
	"scheduled.row.wasFor": "Was for {when}",
	"scheduled.row.notSent": "Not sent.",

	"scheduled.cancel.title": "Cancel this scheduled message?",
	"scheduled.cancel.description":
		"It won't be sent, and what it says is erased everywhere. There is no undo. It was going to {where}: “{snippet}”",
	"scheduled.cancel.keep": "Keep it",
	"scheduled.cancel.confirm": "Cancel and erase",
} as const;
