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

	"level.me.title": "Me & my agent",
	"level.me.description":
		"Your private conversation with your agent, its sessions and the approvals it needs will live here.",
	"level.direct.title": "Direct conversations",
	"level.direct.description":
		"Direct conversations with people and their agents, one to one or in a group, will live here.",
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

	"threads.title": "Threads",
	"threads.loading": "Loading threads…",
	"threads.failed": "Couldn't load this channel.",
	"threads.empty": "No threads yet. New threads appear here as soon as someone posts.",
	"threads.replies.none": "No replies",
	"threads.replies.one": "1 reply",
	"threads.replies.other": "{count} replies",
	"threads.lastActivity": "Last activity {time}",

	"thread.title": "Thread in #{channel}",
	"thread.loading": "Loading thread…",
	"thread.failed": "Couldn't load this thread.",
	"thread.messages": "Messages",

	"message.agent": "agent",
	"message.provenance": "{harness} · {label}",
	"message.provenanceLabel": "Harness and session label",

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
} as const;
