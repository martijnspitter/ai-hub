import { defineReadCommand } from "@/core/commands/read-command";
import { olderThreadsLoaded, spaceThreadsLoaded } from "@/features/channels";
import type { IDirectConversationsAdapter } from "../adapters/direct-conversations.adapter";

/**
 * operationId `list_direct_conversation_threads`. Without `after`: the latest threads, which seed a conversation's
 * chat; `message.posted` keeps it live. With `after` (a cursor): the next page of older threads.
 */
export const ListDirectConversationThreadsCommand = defineReadCommand({
	type: "list_direct_conversation_threads",
	read: (
		a: IDirectConversationsAdapter,
		{ conversationId, after }: { readonly conversationId: string; readonly after?: string },
	) => a.listDirectConversationThreads(conversationId, after),
	store: (page, { after }) =>
		after === undefined ? spaceThreadsLoaded(page) : olderThreadsLoaded(page),
});
