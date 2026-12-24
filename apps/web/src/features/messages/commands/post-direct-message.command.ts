import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IMessagesAdapter } from "../adapters/messages.adapter";
import { messageSending } from "../store/pending-messages.slice";
import type { SendInput } from "../types/send.types";

/**
 * operationId `post_direct_message`: starts a thread in a direct conversation. Shows the message at once (optimistic,
 * keyed by the idempotency key) and resolves to the posted message's id; the message itself arrives as `message.posted`.
 */
export const PostDirectMessageCommand = defineCommand<SendInput, string>(
	"post_direct_message",
	"remote",
);

export function createPostDirectMessageHandler(
	adapter: IMessagesAdapter,
): CommandHandler<ReturnType<typeof PostDirectMessageCommand>> {
	return (command, { dispatch }) => {
		const key = idempotencyKeyOf(command);
		const { spaceId, threadId, body, author, sendAt, addressed } = command.payload;
		if (!sendAt) {
			dispatch(
				messageSending({
					clientId: key,
					spaceId,
					threadId,
					body,
					author,
					...(addressed ? { addressed } : {}),
					createdAt: new Date().toISOString(),
				}),
			);
		}
		return adapter.postDirectMessage(spaceId, body, key, sendAt, addressed);
	};
}
