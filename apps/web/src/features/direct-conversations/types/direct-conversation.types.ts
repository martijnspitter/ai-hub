import type { Actor } from "@/features/channels";

/** A direct conversation between people and/or agents. Each participant's unit (person + agent) can see it. */
export interface DirectConversation {
	readonly id: string;
	/** Actor ids, as the events name them; profiles live in the actors map. */
	readonly participantIds: readonly string[];
	readonly createdAt: string;
	/** When the last message was posted; null before the first one. */
	readonly lastActivityAt: string | null;
}

/** A direct conversation with its participants' profiles, as `list_direct_conversations` returns it. */
export interface DirectConversationSnapshot {
	readonly conversation: DirectConversation;
	readonly participants: readonly Actor[];
	/** Whether you starred it, as the list said: seeds the stars feature, which keeps where stars stand now. */
	readonly starred: boolean;
}

/** Who the web acts as (always the signed-in person) and the other half of their unit, their agent. */
export interface ChatMe {
	readonly actor: Actor;
	readonly user: Actor;
	readonly agent: Actor;
}
