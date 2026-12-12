import { defineAction } from "@/core/actions/action";
import { ChangeSelectionCommand } from "@/core/commands/change-selection.command";
import { AddReactionCommand } from "../commands/add-reaction.command";
import { RemoveReactionCommand } from "../commands/remove-reaction.command";

/**
 * Reactions (#300, #359). An open thread publishes the `thread` context with the `messageId` the pointer or focus is on
 * and the `reactScope` its reaction picker is kept by (`r` opens the picker on that message), and `reactingMessageId` while
 * a picker is open: only then is there one to close (#681). A button runs `add` and `remove` with the message and emoji;
 * the hub decides, and the change arrives as `reaction.added`/`reaction.removed`.
 */
export const reactionActions = [
	defineAction({
		id: "reaction.pick",
		group: "thread",
		label: "actions.reaction.pick",
		where: "thread",
		keybinding: "r",
		command: ({ data }) =>
			data.messageId && data.reactScope
				? ChangeSelectionCommand({
						scope: data.reactScope,
						move: "set",
						ids: [data.messageId],
						id: data.messageId,
					})
				: null,
	}),
	defineAction({
		id: "reaction.close",
		group: "thread",
		label: "actions.reaction.close",
		where: "global",
		command: ({ data }) =>
			data.reactScope && data.reactingMessageId
				? ChangeSelectionCommand({ scope: data.reactScope, move: "clear", ids: [] })
				: null,
	}),
	defineAction({
		id: "reaction.add",
		group: "thread",
		label: "actions.reaction.add",
		where: "global",
		command: ({ data }) =>
			data.messageId && data.emoji
				? AddReactionCommand({ messageId: data.messageId, emoji: data.emoji })
				: null,
	}),
	defineAction({
		id: "reaction.remove",
		group: "thread",
		label: "actions.reaction.remove",
		where: "global",
		command: ({ data }) =>
			data.messageId && data.emoji
				? RemoveReactionCommand({ messageId: data.messageId, emoji: data.emoji })
				: null,
	}),
];
