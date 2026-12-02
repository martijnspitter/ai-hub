import type { HubEvent } from "@/core/store/events";
import type {
	Message,
	MessageDeletedPayload,
	MessageDeletion,
	MessagePostedPayload,
} from "../types/channel.types";

export const CHANNEL_CREATED = "channel.created";
export const MESSAGE_POSTED = "message.posted";
export const MESSAGE_DELETED = "message.deleted";

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const channelEventTypes = [CHANNEL_CREATED, MESSAGE_POSTED, MESSAGE_DELETED] as const;

/** The message a `message.posted` event describes: its actor is the author, its `via` the provenance. */
export function messageFromEvent(
	event: HubEvent & { readonly payload: MessagePostedPayload },
): Message {
	const { message_id, thread_id, space_id, body, cards } = event.payload;
	const via = event.via && (event.via.harness || event.via.label) ? event.via : null;
	return {
		id: message_id,
		threadId: thread_id,
		channelId: space_id,
		author: event.actor,
		body,
		...(cards?.length ? { cards } : {}),
		via,
		createdAt: event.occurred_at,
	};
}

/** The tombstone a `message.deleted` event leaves: what the message said is gone, who deleted it and when stay. */
export function tombstone(
	message: Message,
	event: HubEvent & { readonly payload: MessageDeletedPayload },
): Message {
	const deleted: MessageDeletion = { at: event.occurred_at, by: event.actor };
	const { cards: _cards, ...rest } = message;
	return { ...rest, body: "", deleted };
}

/** A snapshot of a message never brings back what a deletion removed: an older snapshot can land after the event. */
export function keepTombstone(known: Message | undefined, snapshot: Message): Message {
	return known?.deleted && !snapshot.deleted ? known : snapshot;
}
