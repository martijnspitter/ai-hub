// English copy of the notifications feature. Merged into the app bundle in app/i18n.ts.
export const en = {
	"notify.thread": "this thread",
	"notify.trigger": "Notifications for {name}: {mode}",
	"notify.mode.normal": "normal",
	"notify.mode.muted": "muted",
	"notify.mode.following": "following",
	"notify.hint.normal": "Replies in threads you posted in, direct messages, mentions and asks.",
	"notify.hint.muted": "Only asks and mentions reach you.",
	"notify.hint.following": "Every message reaches your inbox.",
	"notify.mute": "Mute {name}",
	"notify.unmute": "Unmute {name}",
	"notify.follow": "Follow {name}",
	"notify.unfollow": "Unfollow {name}",
	"notifications.unsupported": "This browser doesn't support notifications.",

	"notifications.title": "Notifications",
	"notifications.off":
		"Off. Turn them on to hear about mentions, direct messages and replies while this tab is in the background.",
	"notifications.on":
		"On in this browser: mentions, direct messages and replies while this tab is in the background.",
	"notifications.blocked":
		"Blocked in this browser. Allow notifications for this site in its settings to turn them on.",
	"notifications.turnOn": "Turn on",
	"notifications.turnOff": "Turn off",
	"notifications.kind.mention": "{author} mentioned you",
	"notifications.kind.dm": "{author} sent you a message",
	"notifications.kind.reply": "{author} replied in your thread",
	"notifications.kind.follow": "{author} posted in a thread you follow",
	"notifications.kind.ask": "{author} asks you",
	"notifications.kind.confused": "Someone is confused by {author}'s message",
	"notifications.kind.scheduled_message_failed": "A scheduled message couldn't be sent",

	"push.title": "When AI Hub is closed",
	"push.off":
		"Off. Turn it on to hear about mentions, direct messages, asks and replies in this browser even when AI Hub is closed.",
	"push.on":
		"On in this browser: mentions, direct messages, asks and replies reach you even when AI Hub is closed.",
	"push.blocked":
		"Blocked in this browser. Allow notifications for this site in its settings to turn this on.",
	"push.unsupported":
		"This browser can't receive notifications when AI Hub is closed. Use a current desktop browser, or add AI Hub to your home screen on a phone.",
	"push.turnOn": "Turn on",
	"push.turnOff": "Turn off",
	"push.kind.mention": "Someone mentioned you",
	"push.kind.dm": "You have a new direct message",
	"push.kind.reply": "Someone replied in your thread",
	"push.kind.follow": "New activity in a thread you follow",
	"push.kind.ask": "Someone asks you something",
	"push.kind.confused": "Someone is confused by a message",
	"push.kind.scheduled_message_failed": "A scheduled message couldn't be sent",
	"push.kind.other": "You have something new in your inbox",
	"actions.notifications.enable": "Turn on notifications",
	"actions.notifications.disable": "Turn off notifications",
	"actions.push.enable": "Turn on notifications when no tab is open",
	"actions.push.disable": "Turn off notifications when no tab is open",
	"actions.notifications.closeThread": "Close the browser notifications of a thread you read",
} as const;
