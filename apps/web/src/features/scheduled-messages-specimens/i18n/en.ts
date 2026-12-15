// English copy of the workshop's specimens of Send later (#309). Merged into the app bundle in app/i18n.ts.
export const en = {
	"scheduled.specimens.title": "Scheduled messages",
	"scheduled.specimens.description":
		"Send later (#309): the time picker of the composer, edit and reschedule, and the Scheduled list with its empty, loading and error states. Sample data; the controls do nothing.",
	"scheduled.specimens.picker": "The time picker",
	"scheduled.specimens.picker.description":
		'A dialog over the composer, on a phone the usual sheet. Quick choices and "At…"; the chosen time in words, in the viewer\'s time zone; a refusal in words. At least a minute ahead, at most 30 days.',
	"scheduled.specimens.picker.empty": "Send later, nothing chosen yet",
	"scheduled.specimens.picker.quick": "A quick choice",
	"scheduled.specimens.picker.custom": "At… with a date and a time",
	"scheduled.specimens.picker.error": "A time too soon",
	"scheduled.specimens.picker.edit": "Edit: the text and the time",
	"scheduled.specimens.picker.phone": "On a phone",
	"scheduled.specimens.list": "The Scheduled list",
	"scheduled.specimens.list.description":
		"Soonest first: where it goes, its first line, when it goes out, and edit, reschedule, send now, cancel. A message the hub could not send says why and can only be cancelled.",
	"scheduled.specimens.list.ready": "Four messages: one failed, three waiting, one selected",
	"scheduled.specimens.list.empty": "Empty",
	"scheduled.specimens.list.loading": "Loading",
	"scheduled.specimens.list.failed": "Failed to load",
	"scheduled.specimens.line": "Under a composer",
	"scheduled.specimens.line.description":
		"While something of yours is scheduled for the thread, a line under its composer says how many and when the next goes out.",
	"scheduled.sample.where.dev": "#dev",
	"scheduled.sample.where.design": "#design",
	"scheduled.sample.where.bob": "Bob",
	"scheduled.sample.thread.retry": "Retry queue: two retries finish together",
	"scheduled.sample.body.restart":
		"The usage limit has reset: @anna-agent, pick up the retry queue from your last checkpoint.\nStart with the failing test.",
	"scheduled.sample.body.standup":
		"Standup notes for the team are in the doc. Please add yours before 10:00.",
	"scheduled.sample.body.late": "Ping the reviewers on acme/web-app#807 before the freeze.",
	"scheduled.sample.body.check": "Checking on acme/web-app#812: has the review finished?",
} as const;
