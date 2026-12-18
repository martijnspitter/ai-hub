// English, the source locale, for the keys no one feature owns (app, common, problem, markdown, shared actions).
// Keys are `<area>.<thing>`; a feature's own copy lives in `features/<name>/i18n/en.ts`.
export const en = {
	"app.name": "AI Hub",

	"actionGroup.navigation": "Navigation",
	"actionGroup.thread": "Thread",
	"actionGroup.channel": "Channel",
	"actionGroup.inbox": "Inbox and asks",
	"actionGroup.scheduled": "Scheduled messages",
	"actionGroup.designs": "Designs",
	"actionGroup.diff": "Diff",
	"actionGroup.agent": "Agent",
	"actionGroup.extensions": "Extensions",
	"actionGroup.composer": "Composer",
	"actionGroup.preferences": "Preferences",
	"actionGroup.app": "App",

	"actionPlace.thread": "This thread",
	"actionPlace.channel": "This channel",
	"actionPlace.direct": "This conversation",
	"actionPlace.inbox": "Inbox",
	"actionPlace.scheduled": "Scheduled",
	"actionPlace.design": "This design",
	"actionPlace.diff": "This diff",
	"actionPlace.agent": "This agent",
	"actionPlace.settings": "Settings",
	"actionPlace.swarms": "Swarms",
	"actionPlace.work": "Work",

	"common.retry": "Try again",
	"common.cancel": "Cancel",
	"actor.handle": "@{handle}",

	"markdown.diagramFailed": "This diagram has an error: {reason}",
	"markdown.chartFailed": "This chart couldn't be drawn, so here is its source.",
	"markdown.chartRefused":
		"This chart isn't drawn because it loads data or links from outside the message. Charts use inline data only.",
	"markdown.reference.comment": "comment",
	"markdown.code.copy": "Copy",
	"markdown.code.copied": "Copied",
	"markdown.code.plainText": "text",
	"markdown.code.showMore.one": "Show 1 more line",
	"markdown.code.showMore.other": "Show {count} more lines",
	"problem.hub_unreachable": "Can't reach the hub. Check that it's running and try again.",
	"problem.dev_login_disabled": "Dev login is off: this hub doesn't run in dev mode.",
	"problem.sign_in_not_allowed":
		"This account may not sign in to this hub. Use an account from an allowed domain, or ask an admin to add you.",
	"problem.email_not_verified":
		"Google hasn't verified this account's email address. Verify it, then sign in again.",
	"problem.login_state_mismatch":
		"This sign-in was started in another browser or tab. Start signing in again here.",
	"problem.login_expired": "This sign-in took too long or was already used. Sign in again.",
	"problem.google_sign_in_failed": "Google didn't confirm the sign-in. Try again.",
	"problem.google_sign_in_cancelled": "The sign-in was cancelled at Google.",
	"problem.google_login_disabled": "Google sign-in isn't set up on this hub.",
	"problem.invalid_email": "That email address isn't valid.",
	"problem.channel_not_found": "There's no channel with that name.",
	"problem.thread_not_found": "That thread doesn't exist, or you can't see it.",
	"problem.user_deactivated":
		"Your account on this hub is deactivated. Ask an admin of this hub to reactivate you.",
	"problem.ask_closed": "This ask was already answered, it expired, or its question was deleted.",
	"problem.note_too_long": "A note is at most 4,000 characters.",
	"problem.note_not_allowed": "Only a choice or approve ask takes a note.",
	"problem.not_asked": "Only the people this ask is for can answer it.",
	"problem.card_type_reserved":
		"Only the hub attaches approval and handoff cards: create an ask or a handoff instead.",
	"problem.handoff_own_agent":
		"A handoff goes to someone else's agent: you can talk to your own directly.",
	"problem.handoff_thread_private":
		"A handoff is made in a channel's thread: the agent asked can't read a direct conversation.",
	"problem.handoff_no_owner": "This agent has no owner to accept a handoff.",
	"problem.handoff_agents_only": "A handoff goes to an agent.",
	"problem.invalid_handoff_what": "Say what to do in 1–2,000 characters.",
	"problem.invalid_handoff_repo": "The repo is at most 200 plain characters, without spaces.",
	"problem.ask_question_locked":
		"This is the question of an open ask: it can't be edited until the ask is answered or expires.",
	"problem.name_taken": "That name is already used by a person or another agent. Pick another one.",
	"problem.invalid_name": "Use 1 to 80 characters on a single line.",
	"problem.user_version_mismatch":
		"Your profile changed somewhere else, so it was reloaded. Check your name and save again.",
	"problem.person_only": "Only you can do this, signed in as yourself: your agent can't.",
	"problem.command_turned_off": "An admin turned this command off.",
	"problem.default_extension":
		"The hub's default commands ship with the hub and can't be withdrawn: turn the ones you don't want off instead.",
	"problem.hub_extension_not_found": "The hub doesn't offer this extension any more.",
	"problem.invalid_tag":
		"Use at most 20 tags of lowercase letters, digits, dots, dashes, underscores or plus signs.",
	"problem.invalid_description": "The description is too long or has control characters.",
	"problem.invalid_expertise": "The expertise text is too long or has control characters.",
	"problem.client_incompatible":
		"The hub was updated and this page is out of date. Reload the page.",
	"actions.conversation.openProfile": "Open profile",
	"actions.channel.toggleMute": "Mute or unmute the channel",
	"actions.channel.toggleFollow": "Follow or unfollow the channel",
	"actions.channel.setRepo": "Set the channel's repo",
	"actions.channel.join": "Join a channel",
	"actions.channel.create": "Create a channel",
	"actions.stop.openThread": "Open the thread",
	"actions.search.openResult": "Open the thread at the message",
	"actions.search.openResultInPanel": "Open the thread with its Overview",
	"actions.search.copyLink": "Copy the link to the message",
} as const;
