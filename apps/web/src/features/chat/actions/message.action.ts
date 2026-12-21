import { defineAction } from "@/core/actions/action";
import { withIdempotencyKey, withQuietFailure } from "@/core/commands/command";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import { thenOpenIf } from "@/core/commands/then-open";
import { ChangeDraftCommand } from "../commands/change-draft.command";
import { CreateDirectConversationCommand } from "../commands/create-direct-conversation.command";
import { DiscardPendingMessageCommand } from "../commands/discard-pending-message.command";
import { ListDirectConversationThreadsCommand } from "../commands/list-direct-conversation-threads.command";
import { PostDirectMessageCommand } from "../commands/post-direct-message.command";
import { PostMessageCommand } from "../commands/post-message.command";
import { ReplyToThreadCommand } from "../commands/reply-to-thread.command";

/**
 * What the composer (or a retry) gives `message.send` in the context's data (`toSendContext`): `kind` (`channel` or
 * `direct`), `spaceId`, `threadId` (empty starts a thread), `body`, the author (`authorType`, `authorId`,
 * `authorHandle`, `authorName`), for a reply `answersAskId` (the open text ask it answers, #271), for a new thread in a channel `repo` (#522), for a new thread in a direct conversation `addressed` (the handles it is for, #833) and, to retry a refused message with its first idempotency key, `clientId`.
 * The New thread form (#769) also sends `form`: it shows a refusal itself, so no notice. With `sendAt` (RFC 3339, with
 * `form`) the message is scheduled instead (Send later, #309).
 */
export const messageActions = [
	defineAction({
		id: "message.send",
		group: "composer",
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
				...(data.sendAt ? { sendAt: data.sendAt } : {}),
				author: {
					type: (data.authorType ?? "user") as "user" | "agent" | "integration" | "system",
					id: data.authorId,
					handle: data.authorHandle ?? "",
					display_name: data.authorName ?? "",
				},
			};
			const command = data.threadId
				? ReplyToThreadCommand({
						...input,
						threadId: data.threadId,
						...(data.answersAskId ? { answersAskId: data.answersAskId } : {}),
					})
				: data.kind === "channel"
					? PostMessageCommand({
							...input,
							threadId: null,
							...(data.repo ? { repo: data.repo } : {}),
						})
					: PostDirectMessageCommand({
							...input,
							threadId: null,
							...(data.addressed ? { addressed: data.addressed.split(",") } : {}),
						});
			const keyed = data.clientId ? withIdempotencyKey(command, data.clientId) : command;
			return data.form === "true" ? withQuietFailure(keyed) : keyed;
		},
	}),
	// While the composer shows "Your reply answers …'s question" (#271): it publishes its draft `scope` and whether it
	// is `withoutAnswer` now. A draft command, like typing.
	defineAction({
		id: "message.toggleAnswer",
		group: "composer",
		label: "actions.message.toggleAnswer",
		where: "composer-ask",
		keybinding: "mod+alt+a",
		whileTyping: true,
		command: ({ data }) =>
			data.scope
				? ChangeDraftCommand({
						scope: data.scope,
						change: { withoutAnswer: data.withoutAnswer !== "true" },
					})
				: null,
	}),
	defineAction({
		id: "message.discard",
		group: "composer",
		label: "actions.message.discard",
		where: "global",
		command: ({ data }) =>
			data.clientId ? DiscardPendingMessageCommand({ clientId: data.clientId }) : null,
	}),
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
