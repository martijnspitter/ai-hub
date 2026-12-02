import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { olderThreadsLoaded, spaceThreadsLoaded } from "@/features/channels";
import type { IChatAdapter } from "../adapters/chat.adapter";

/**
 * operationId `list_direct_conversation_threads`. Without `after`: the latest threads, which seed a conversation's
 * chat; `message.posted` keeps it live. With `after` (a cursor): the next page of older threads.
 */
export const ListDirectConversationThreadsCommand = defineCommand<
	{ readonly conversationId: string; readonly after?: string },
	void
>("list_direct_conversation_threads", "remote");

export function createListDirectConversationThreadsHandler(
	adapter: IChatAdapter,
): CommandHandler<ReturnType<typeof ListDirectConversationThreadsCommand>> {
	return async ({ payload: { conversationId, after } }, { dispatch }) => {
		const page = await adapter.listDirectConversationThreads(conversationId, after);
		dispatch(after === undefined ? spaceThreadsLoaded(page) : olderThreadsLoaded(page));
	};
}
