import { useSelector } from "react-redux";
import {
	type ConversationsRootState,
	selectActors,
	selectConversation,
	selectConversations,
	selectConversationsLoaded,
	selectSelfConversation,
} from "../store/conversations.slice";
import type { Actor, DirectConversation } from "../types/chat.types";

export interface ConversationsRecord {
	/** Latest activity first, the conversation with your own agent included. */
	readonly conversations: readonly DirectConversation[];
	readonly self: DirectConversation | null;
	readonly actors: Readonly<Record<string, Actor>>;
	readonly loaded: boolean;
}

export function useConversationsRepository(): ConversationsRecord {
	return {
		conversations: useSelector(selectConversations),
		self: useSelector(selectSelfConversation),
		actors: useSelector(selectActors),
		loaded: useSelector(selectConversationsLoaded),
	};
}

export function useConversationRepository(id: string | null): DirectConversation | null {
	return useSelector((state: ConversationsRootState) =>
		id ? selectConversation(state, id) : null,
	);
}
