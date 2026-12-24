import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IMessagesAdapter } from "../adapters/messages.adapter";
import { messageSending } from "../store/pending-messages.slice";
import type { SendInput } from "../types/send.types";

/**
 * operationId `reply_to_thread`: replies in a thread of a channel or a direct conversation. Shows the message at once (optimistic,
 * keyed by the idempotency key) and resolves to the posted message's id; the message itself arrives as `message.posted`.
 */
export const ReplyToThreadCommand = defineCommand<
	SendInput & { readonly threadId: string },
	string
>("reply_to_thread", "remote");

export function createReplyToThreadHandler(
	adapter: IMessagesAdapter,
): CommandHandler<ReturnType<typeof ReplyToThreadCommand>> {
	return (command, { dispatch }) => {
		const key = idempotencyKeyOf(command);
		const { spaceId, threadId, body, author, answersAskId, sendAt } = command.payload;
		if (!sendAt) {
			dispatch(
				messageSending({
					clientId: key,
					spaceId,
					threadId,
					body,
					author,
					createdAt: new Date().toISOString(),
				}),
			);
		}
		return adapter.replyToThread(threadId, body, key, answersAskId, sendAt);
	};
}
