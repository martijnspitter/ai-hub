import { MESSAGE_POSTED } from "@/features/channels";

/** The event types the direct-conversations feature projects. `message.posted` is also the channels feature's: listed twice, so this feature does not depend on that. */
export const DIRECT_CONVERSATION_CREATED = "direct_conversation.created";
export const PARTICIPANT_ADDED = "direct_conversation.participant_added";

export const conversationEventTypes = [
	DIRECT_CONVERSATION_CREATED,
	PARTICIPANT_ADDED,
	MESSAGE_POSTED,
] as const;
