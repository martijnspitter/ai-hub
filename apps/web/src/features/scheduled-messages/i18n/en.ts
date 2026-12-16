// English copy of the scheduled-messages feature (#309). Merged into the app bundle in app/i18n.ts.
export const en = {
	"nav.scheduled": "Scheduled",
	"scheduled.countLabel": "Scheduled messages",
	"scheduled.count": "Scheduled ({count})",
	"actions.nav.scheduled": "Go to your scheduled messages",
	"actions.composer.sendLater": "Send later…",
	"actions.scheduled.edit": "Edit the scheduled message",
	"actions.scheduled.reschedule": "Reschedule the message",
	"actions.scheduled.update": "Save the scheduled message",
	"actions.scheduled.sendNow": "Send the scheduled message now",
	"actions.scheduled.askCancel": "Cancel the scheduled message…",
	"actions.scheduled.dropCancel": "Keep the scheduled message",
	"actions.scheduled.cancel": "Cancel the scheduled message and erase its text",

	"scheduled.sendLater": "Send later",
	"scheduled.sendLater.hint": "Send later · {keys}",

	"scheduled.line.next": "Next: {when}",
	"scheduled.line.open": "View",

	"scheduled.when.today": "Today at {time}",
	"scheduled.when.tomorrow": "Tomorrow at {time}",
	"scheduled.when.day": "{day} at {time}",
	"scheduled.relative.moment": "in under a minute",
	"scheduled.relative.minutes": "in {count} min",
	"scheduled.relative.hours": "in {count} h",
	"scheduled.relative.days": "in {count} days",
	"scheduled.relative.sending": "Sending…",

	"scheduled.picker.title.create": "Send later",
	"scheduled.picker.title.edit": "Edit scheduled message",
	"scheduled.picker.title.reschedule": "Reschedule",
	"scheduled.picker.description.create":
		"The hub sends it as you, to {where}, at the time you choose.",
	"scheduled.picker.description.edit": "Change the text or the time. It goes to {where}.",
	"scheduled.picker.description.reschedule": "Pick a new time for the message to {where}.",
	"scheduled.picker.close": "Close",
	"scheduled.picker.body": "Message",
	"scheduled.picker.when": "When",
	"scheduled.picker.date": "Date",
	"scheduled.picker.time": "Time",
	"scheduled.picker.preview": "Goes out {when}.",
	"scheduled.picker.zone": "Times are in your time zone, {zone}.",
	"scheduled.picker.cancel": "Cancel",
	"scheduled.picker.sending": "Saving…",
	"scheduled.picker.submit.create": "Schedule",
	"scheduled.picker.submit.edit": "Save",
	"scheduled.picker.submit.reschedule": "Reschedule",
	"scheduled.choice.inOneHour": "In 1 hour",
	"scheduled.choice.inThreeHours": "In 3 hours",
	"scheduled.choice.tomorrow": "Tomorrow morning",
	"scheduled.choice.monday": "Monday morning",
	"scheduled.choice.custom": "At…",

	"scheduled.error.choose": "Choose when it should go out.",
	"scheduled.error.incomplete": "Pick a date and a time.",
	"scheduled.error.tooSoon": "Pick a time at least 1 minute from now.",
	"scheduled.error.tooFar": "Pick a time within the next 30 days (until {latest}).",
	"scheduled.error.empty": "A message needs some text.",
	"scheduled.error.refused": "The message couldn't be scheduled. Try again.",

	"scheduled.postedLate": "scheduled for {time}",

	"problem.schedule_too_soon": "Pick a time at least 1 minute from now.",
	"problem.schedule_too_far": "Pick a time within the next 30 days.",
	"problem.too_many_scheduled_messages":
		"You have 50 messages scheduled already. Send or cancel one first.",
	"problem.scheduled_message_not_found":
		"That scheduled message is gone: it was sent or cancelled.",
	"problem.scheduled_message_closed":
		"That message was sent, cancelled or could not be sent, so it can't be changed.",
	"problem.scheduled_message_version_mismatch":
		"It changed since you opened it, maybe on another device. Close this and open it again.",
	"problem.schedule_cannot_answer_ask":
		"A scheduled reply can't answer a question. Send it now to answer.",
	"problem.secret_detected":
		"This seems to contain a secret (a key or a password). Take it out and try again.",

	"scheduled.failure.thread_not_found":
		"You can't see that thread any more, so there was nowhere to send it.",
	"scheduled.failure.conversation_not_found":
		"You're not in that conversation any more, so there was nowhere to send it.",
	"scheduled.failure.channel_not_found":
		"You can't write in {where} any more, so there was nowhere to send it.",
	"scheduled.failure.agent_loop_limit":
		"The hub held it back: your agent had posted too much in a row.",
	"scheduled.failure.agent_budget_exceeded":
		"The hub held it back: your agent had used up its budget for posting.",
	"scheduled.failure.secret_detected":
		"The hub held it back: it seems to contain a secret. Cancel it and send a clean one.",
	"scheduled.failure.schedule_overdue":
		"The hub was down at its time and it was more than a day late, so it wasn't sent.",
	"scheduled.failure.scheduled_author_inactive":
		"The account it was written for was deactivated before it was due, so it wasn't sent.",
	"scheduled.failure.unknown": "It couldn't be posted.",
} as const;
