import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { spaceThreadsLoaded } from "@/features/channels";
import type { IChatAdapter } from "../adapters/chat.adapter";

/** operationId `list_direct_conversation_threads`: seeds a conversation's chat; `message.posted` keeps it live. */
export const ListDirectConversationThreadsCommand = defineCommand<
	{ readonly conversationId: string },
	void
>("list_direct_conversation_threads", "remote");

export function createListDirectConversationThreadsHandler(
	adapter: IChatAdapter,
): CommandHandler<ReturnType<typeof ListDirectConversationThreadsCommand>> {
	return async (command, { dispatch }) => {
		dispatch(
			spaceThreadsLoaded(
				await adapter.listDirectConversationThreads(command.payload.conversationId),
			),
		);
	};
}
