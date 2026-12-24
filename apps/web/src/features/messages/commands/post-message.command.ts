import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IMessagesAdapter } from "../adapters/messages.adapter";
import { messageSending } from "../store/pending-messages.slice";
import type { SendInput } from "../types/send.types";

/**
 * operationId `post_message`: starts a thread in a channel. Shows the message at once (optimistic,
 * keyed by the idempotency key) and resolves to the posted message's id; the message itself arrives as `message.posted`.
 * With `sendAt` the hub holds it (202, #309): nothing is shown and it resolves to the scheduled message's id, which
 * arrives as `message.scheduled`.
 */
export const PostMessageCommand = defineCommand<SendInput, string>("post_message", "remote");

export function createPostMessageHandler(
	adapter: IMessagesAdapter,
): CommandHandler<ReturnType<typeof PostMessageCommand>> {
	return (command, { dispatch }) => {
		const key = idempotencyKeyOf(command);
		const { spaceId, threadId, body, author, repo, sendAt } = command.payload;
		if (!sendAt) {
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
		}
		return adapter.postMessage(spaceId, body, key, repo, sendAt);
	};
}
