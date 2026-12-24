import { useSelector } from "react-redux";
import type { Actor } from "@/features/channels";
import { derivedAgentName } from "@/shared/lib/actor-names";
import {
	type ConversationsRootState,
	selectActors,
	selectChatMe,
	selectConversation,
	selectConversations,
	selectConversationsLoaded,
	selectSelfConversation,
} from "../store/conversations.slice";
import type { DirectConversation } from "../types/direct-conversation.types";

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

/** The name you gave your agent (#402), or null while it is shown by the derived "Anna's agent". */
export function useMyAgentNameRepository(): string | null {
	const me = useSelector(selectChatMe);
	return me && me.agent.display_name !== derivedAgentName(me.user.display_name)
		? me.agent.display_name
		: null;
}

export function useConversationRepository(id: string | null): DirectConversation | null {
	return useSelector((state: ConversationsRootState) =>
		id ? selectConversation(state, id) : null,
	);
}
