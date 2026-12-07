import { MESSAGE_POSTED } from "@/features/channels";

/** The event types the chat feature projects. `message.posted` is also the channels feature's: listed twice, so chat does not depend on that. */
export const DIRECT_CONVERSATION_CREATED = "direct_conversation.created";
export const PARTICIPANT_ADDED = "direct_conversation.participant_added";
/** Someone signed in for the first time (apps/hub/internal/server/modules/identity/domain.UserJoined): they can be mentioned. */
export const USER_JOINED = "user.joined";

export const chatEventTypes = [
	DIRECT_CONVERSATION_CREATED,
	PARTICIPANT_ADDED,
	USER_JOINED,
	MESSAGE_POSTED,
] as const;

/** Payload of `user.joined` (the fields the chat uses). */
export interface UserJoinedPayload {
	readonly user_id: string;
	readonly handle: string;
	readonly display_name: string;
}
