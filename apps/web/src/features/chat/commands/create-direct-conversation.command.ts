import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import { paths } from "@/shared/lib/paths";
import type { IChatAdapter } from "../adapters/chat.adapter";

/**
 * operationId `create_direct_conversation`: starts (or continues) the conversation with exactly these handles and
 * resolves to its id. The conversation itself arrives as `direct_conversation.created`.
 */
export const CreateDirectConversationCommand = defineCommand<
	{
		readonly handles: readonly string[];
		/** Open the conversation once it is started (the command centre's "New conversation" view). */
		readonly open?: boolean;
	},
	string
>("create_direct_conversation", "remote");

export function createCreateDirectConversationHandler(
	adapter: IChatAdapter,
	navigate: (path: string) => void = () => undefined,
): CommandHandler<ReturnType<typeof CreateDirectConversationCommand>> {
	return async (command) => {
		const id = await adapter.createDirectConversation(
			command.payload.handles,
			idempotencyKeyOf(command),
		);
		if (command.payload.open) {
			navigate(paths.conversation(id));
		}
		return id;
	};
}
