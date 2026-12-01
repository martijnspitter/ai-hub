import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IChatAdapter } from "../adapters/chat.adapter";

/**
 * operationId `create_direct_conversation`: starts (or continues) the conversation with exactly these handles and
 * resolves to its id. The conversation itself arrives as `direct_conversation.created`.
 */
export const CreateDirectConversationCommand = defineCommand<
	{ readonly handles: readonly string[] },
	string
>("create_direct_conversation", "remote");

export function createCreateDirectConversationHandler(
	adapter: IChatAdapter,
): CommandHandler<ReturnType<typeof CreateDirectConversationCommand>> {
	return (command) =>
		adapter.createDirectConversation(command.payload.handles, idempotencyKeyOf(command));
}
