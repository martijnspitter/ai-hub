import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IChatAdapter } from "../adapters/chat.adapter";
import { conversationsLoaded } from "../store/snapshots";

/** operationId `list_direct_conversations`: seeds the conversation list; `direct_conversation.*` keeps it live. */
export const ListDirectConversationsCommand = defineCommand<void, void>(
	"list_direct_conversations",
	"remote",
);

export function createListDirectConversationsHandler(
	adapter: IChatAdapter,
): CommandHandler<ReturnType<typeof ListDirectConversationsCommand>> {
	return async (_command, { dispatch }) => {
		dispatch(conversationsLoaded(await adapter.listDirectConversations()));
	};
}
