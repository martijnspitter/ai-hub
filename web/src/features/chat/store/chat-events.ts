/** The event types the chat feature projects (besides `message.posted`, which the channels feature subscribes to). */
export const DIRECT_CONVERSATION_CREATED = "direct_conversation.created";
export const PARTICIPANT_ADDED = "direct_conversation.participant_added";

export const chatEventTypes = [DIRECT_CONVERSATION_CREATED, PARTICIPANT_ADDED] as const;
