// English copy of the chat feature. Merged into the app bundle in app/i18n.ts.
export const en = {
	"threads.replies.one": "1 reply",
	"threads.replies.other": "{count} replies",
	"threads.lastActivity": "Last activity {time}",
	"chat.failed": "Couldn't load this conversation.",
	"chat.empty": "No messages yet. Say hello below.",
	"chat.empty.channel": "No threads yet. Start the first one with New thread.",
	"chat.archived.show": "Archived",
	"chat.archived.hide": "Back to threads",
	"chat.archived.hint":
		"Threads closed for a while are put away here. They stay reachable by link and search.",
	"chat.archived.title": "Archived threads",
	"chat.archived.empty": "No archived threads. Closed threads move here after a couple of days.",
	"chat.empty.agent": "Say hello to your agent. It answers here, from your machine.",
	"chat.empty.noRunner":
		"Your agent is not running yet. Messages you send now wait in its inbox and are answered once you connect a machine.",
	"chat.messages": "Messages",
	"chat.reply": "Reply",
	"chat.openThread": "Open thread",
	"chat.composer.label": "Message {name}",
	"chat.agents.count": "Agents: {count}",
	"channel.menu.label": "Channel {name}",
	"channel.menu.repo": "Repo…",
	"actions.channel.toggleArchived": "Show or hide a channel's archived threads",
} as const;
