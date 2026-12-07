import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IChatAdapter } from "../adapters/chat.adapter";
import { messageSending } from "../store/pending-messages.slice";
import type { SendInput } from "../types/chat.types";

/**
 * operationId `post_message`: starts a thread in a channel. Shows the message at once (optimistic,
 * keyed by the idempotency key) and resolves to the posted message's id; the message itself arrives as `message.posted`.
 */
export const PostMessageCommand = defineCommand<SendInput, string>("post_message", "remote");

export function createPostMessageHandler(
	adapter: IChatAdapter,
): CommandHandler<ReturnType<typeof PostMessageCommand>> {
	return (command, { dispatch }) => {
		const key = idempotencyKeyOf(command);
		const { spaceId, threadId, body, author, repo } = command.payload;
		dispatch(
			messageSending({
				clientId: key,
				spaceId,
				threadId,
				body,
				author,
				...(repo ? { repo } : {}),
				createdAt: new Date().toISOString(),
			}),
		);
		return adapter.postMessage(command.payload.spaceId, body, key, repo);
	};
}
