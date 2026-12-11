import { defineReadCommand } from "@/core/commands/read-command";
import type { IChatAdapter } from "../adapters/chat.adapter";
import { conversationsLoaded } from "../store/snapshots";

/** operationId `list_direct_conversations`: seeds the conversation list; `direct_conversation.*` keeps it live. */
export const ListDirectConversationsCommand = defineReadCommand({
	type: "list_direct_conversations",
	read: (a: IChatAdapter) => a.listDirectConversations(),
	store: conversationsLoaded,
	returns: true,
});
