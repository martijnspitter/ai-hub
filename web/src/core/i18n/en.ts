// English, the source locale. Keys are `<area>.<thing>`; `problem.<code>` keys translate API problem codes.
export const en = {
	"app.name": "AI Hub",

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

	"notices.label": "Notices",
	"notices.dismiss": "Dismiss",

	"problem.hub_unreachable": "Can't reach the hub. Check that it's running and try again.",
} as const;
