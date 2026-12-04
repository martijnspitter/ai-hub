import { defineAction } from "@/core/actions/action";
import { withIdempotencyKey } from "@/core/commands/command";
import { CreateDirectConversationCommand } from "../commands/create-direct-conversation.command";
import { DiscardPendingMessageCommand } from "../commands/discard-pending-message.command";
import { ListDirectConversationThreadsCommand } from "../commands/list-direct-conversation-threads.command";
import { PostDirectMessageCommand } from "../commands/post-direct-message.command";
import { PostMessageCommand } from "../commands/post-message.command";
import { ReplyToThreadCommand } from "../commands/reply-to-thread.command";

/**
 * What the composer (or a retry) gives `message.send` in the context's data (`toSendContext`): `kind` (`channel` or
 * `direct`), `spaceId`, `threadId` (empty starts a thread), `body`, the author (`authorType`, `authorId`,
 * `authorHandle`, `authorName`) and, to retry a refused message with its first idempotency key, `clientId`.
 */
export const messageActions = [
	defineAction({
		id: "message.send",
		label: "actions.message.send",
		where: "global",
		keybinding: "mod+enter",
		whileTyping: true,
		command: ({ data }) => {
			if (!data.spaceId || !data.body || !data.authorId) {
				return null;
			}
			const input = {
				spaceId: data.spaceId,
				body: data.body,
				author: {
					type: (data.authorType ?? "user") as "user" | "agent" | "integration" | "system",
					id: data.authorId,
					handle: data.authorHandle ?? "",
					display_name: data.authorName ?? "",
				},
			};
			const command = data.threadId
				? ReplyToThreadCommand({ ...input, threadId: data.threadId })
				: data.kind === "channel"
					? PostMessageCommand({ ...input, threadId: null })
					: PostDirectMessageCommand({ ...input, threadId: null });
			return data.clientId ? withIdempotencyKey(command, data.clientId) : command;
		},
	}),
	defineAction({
		id: "message.discard",
		label: "actions.message.discard",
		where: "global",
		command: ({ data }) =>
			data.clientId ? DiscardPendingMessageCommand({ clientId: data.clientId }) : null,
	}),
	defineAction({
		id: "conversation.start",
		label: "actions.conversation.start",
		where: "global",
		command: ({ data }) =>
			data.handles ? CreateDirectConversationCommand({ handles: data.handles.split(",") }) : null,
	}),
	defineAction({
		id: "conversation.loadOlderThreads",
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
