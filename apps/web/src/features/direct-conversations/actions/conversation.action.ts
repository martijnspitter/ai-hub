import { defineAction } from "@/core/actions/action";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import { thenOpenIf } from "@/core/commands/then-open";
import { CreateDirectConversationCommand } from "../commands/create-direct-conversation.command";
import { ListDirectConversationThreadsCommand } from "../commands/list-direct-conversation-threads.command";

export const conversationActions = [
	defineAction({
		id: "conversation.start",
		group: "navigation",
		label: "actions.conversation.start",
		where: "global",
		command: ({ data }) =>
			data.handles
				? thenOpenIf(
						data.open,
						CreateDirectConversationCommand({ handles: data.handles.split(",") }),
					)
				: null,
	}),
	// `g d` and the root row: the command centre in the view of people and agents to talk to.
	defineAction({
		id: "conversation.new",
		group: "navigation",
		label: "actions.conversation.new",
		where: "global",
		keybinding: "g d",
		command: () => OpenCommandViewCommand({ view: "chat.direct" }),
	}),
	defineAction({
		id: "conversation.loadOlderThreads",
		group: "navigation",
		label: "actions.conversation.loadOlderThreads",
		where: "global",
		command: ({ data }) =>
			data.conversationId && data.after
				? ListDirectConversationThreadsCommand({
						conversationId: data.conversationId,
						after: data.after,
					})
				: null,
	}),
];
