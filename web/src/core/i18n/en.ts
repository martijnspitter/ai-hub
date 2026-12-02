// English, the source locale. Keys are `<area>.<thing>`; `problem.<code>` keys translate API problem codes.
export const en = {
	"app.name": "AI Hub",

	"common.retry": "Try again",
	"actor.handle": "@{handle}",

	"session.loading": "Connecting to the hub…",
	"session.failed": "Couldn't reach the hub.",
	"session.title": "Sign in",
	"session.devDescription":
		"This hub runs in dev mode: sign in with any email, no password needed.",
	"session.email": "Email",
	"session.displayName": "Display name",
	"session.displayNameHint": "Optional. Used the first time you sign in.",
	"session.signIn": "Sign in",
	"session.signInWithGoogle": "Sign in with Google",
	"session.or": "or",
	"session.loadingProviders": "Loading sign-in options…",
	"session.providersFailed": "Couldn't load the sign-in options.",
	"session.noProviders":
		"This hub has no way to sign in configured. Ask its admin to set up Google sign-in.",
	"session.signingIn": "Signing in…",
	"session.account": "Account",
	"session.signOut": "Sign out",

	"nav.label": "Levels",
	"nav.me": "Me & my agent",
	"nav.direct": "Direct",
	"nav.teams": "Teams",
	"nav.channels": "Channels",
	"nav.overview": "Overview",
	"nav.inbox": "Inbox",
	"nav.later": "later",

	"level.direct.title": "Direct conversations",
	"level.later.description": "This level arrives in a later slice.",

	"notFound.title": "There's nothing here.",
	"notFound.home": "Go to Me & my agent",

	"connection.label": "Live updates",
	"connection.idle": "Offline",
	"connection.connecting": "Connecting…",
	"connection.open": "Live",
	"connection.reconnecting": "Reconnecting…",
	"connection.closed": "Disconnected",

	"serverInfo.title": "This hub",
	"serverInfo.refresh": "Refresh",
	"serverInfo.loading": "Loading…",
	"serverInfo.failed": "Couldn't load hub details.",
	"serverInfo.version": "Hub {version}",
	"serverInfo.apiVersion": "API {version}",
	"serverInfo.devMode": "dev mode",

	"channels.title": "Channels",
	"channels.empty": "No channels yet. New channels appear here as soon as someone creates one.",
	"channels.name": "#{name}",

	"threads.replies.one": "1 reply",
	"threads.replies.other": "{count} replies",
	"threads.lastActivity": "Last activity {time}",

	"thread.loading": "Loading thread…",
	"thread.failed": "Couldn't load this thread.",
	"thread.messages": "Messages",

	"message.agent": "agent",
	"message.onBehalfOf": "{agent} · on behalf of {owner}",
	"message.provenance": "{harness} · {label}",
	"message.provenanceLabel": "Harness and session label",
	"message.deleted": "Message deleted by {by} · {time}",

	"card.facts": "Facts",

	"markdown.diagramFailed": "This diagram couldn't be drawn, so here is its source.",
	"markdown.chartFailed": "This chart couldn't be drawn, so here is its source.",
	"markdown.chartRefused":
		"This chart isn't drawn because it loads data or links from outside the message. Charts use inline data only.",

	"chat.nav": "Conversations",
	"chat.browse": "All",
	"chat.new.short": "New",
	"chat.new.label": "New conversation",
	"chat.new.description":
		"Talk to people and agents, one to one or in a group. Talking to the same people again continues that conversation.",
	"chat.new.who": "Who",
	"chat.new.placeholder": "@anna @bob/agent",
	"chat.new.hint": "Handles of people (@anna) and agents (@anna/agent). Tab completes.",
	"chat.new.start": "Start conversation",
	"chat.new.starting": "Starting…",
	"chat.self.description": "Your own conversation with your agent.",
	"chat.agentOf": "{name}'s agent",
	"chat.someone": "Someone",
	"chat.separator": ", ",
	"chat.unread": "{count} unread",
	"chat.loading": "Loading…",
	"chat.failed": "Couldn't load this conversation.",
	"chat.empty": "No messages yet. Say hello below.",
	"chat.loadOlder": "Load older threads",
	"chat.loadingOlder": "Loading older threads…",
	"chat.messages": "Messages",
	"chat.reply": "Reply",
	"chat.composer.label": "Message {name}",
	"chat.send": "Send",
	"chat.sending": "Sending…",
	"chat.retry": "Retry",
	"chat.discard": "Discard",
	"chat.suggestions": "People and agents",

	"thread.title.panel": "Thread",
	"thread.close": "Close",
	"thread.composer.label": "Reply in thread",

	"inbox.title": "Inbox",
	"inbox.loading": "Loading your inbox…",
	"inbox.empty": "Inbox zero: nothing needs you.",
	"inbox.countLabel": "Items that need you",
	"inbox.kind.mention": "Mention",
	"inbox.kind.dm": "Direct message",
	"inbox.kind.reply": "Reply",
	"inbox.kind.ask": "Ask",
	"inbox.kind.wake": "Wake-up approval",
	"inbox.ask.answers": "Answer",
	"inbox.ask.approve": "Approve",
	"inbox.ask.approveTalk": "Approve as talk-only",
	"inbox.ask.deny": "Deny",
	"inbox.ask.textHint": "Answer in words with: hub ask answer {id} <text>",
	"inbox.where.direct": "Direct conversation",
	"inbox.open": "Open",
	"inbox.done": "Done",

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
	"notifications.kind.ask": "{author} asks you",

	"notices.label": "Notices",
	"notices.dismiss": "Dismiss",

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
	"problem.ask_closed": "This ask was already answered, or it expired.",
	"problem.not_asked": "Only the people this ask is for can answer it.",
	"problem.person_only": "Only you can do this, signed in as yourself: your agent can't.",
	"problem.client_incompatible":
		"The hub was updated and this page is out of date. Reload the page.",
} as const;
