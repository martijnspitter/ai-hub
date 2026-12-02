import type { HubEvent } from "@/core/store/events";
import type { Message, MessagePostedPayload } from "../types/channel.types";

export const CHANNEL_CREATED = "channel.created";
export const MESSAGE_POSTED = "message.posted";

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const channelEventTypes = [CHANNEL_CREATED, MESSAGE_POSTED] as const;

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
