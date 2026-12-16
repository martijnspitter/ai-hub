import { type HubEvent, type HubEventOf, isEventOfType } from "@/core/store/events";

export const INBOX_ITEM_CREATED = "inbox.item_created";
export const INBOX_ITEM_DELIVERED = "inbox.item_delivered";
export const INBOX_ITEM_ACKED = "inbox.item_acked";
export const INBOX_ITEM_DONE = "inbox.item_done";
export const INBOX_ITEM_DISMISSED = "inbox.item_dismissed";
export const ASK_CREATED = "ask.created";
export const ASK_ANSWERED = "ask.answered";
export const ASK_EXPIRED = "ask.expired";
export const ASK_CANCELLED = "ask.cancelled";
// Send later (#309): what an item of kind scheduled_message_failed says comes from the author's own scheduled events.
export const MESSAGE_SCHEDULED = "message.scheduled";
export const MESSAGE_SCHEDULE_EDITED = "message.schedule_edited";
export const MESSAGE_SCHEDULE_FAILED = "message.schedule_failed";
export const MESSAGE_SCHEDULE_CANCELLED = "message.schedule_cancelled";
export const MESSAGE_POSTED = "message.posted";

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const inboxEventTypes = [
	INBOX_ITEM_CREATED,
	INBOX_ITEM_DELIVERED,
	INBOX_ITEM_ACKED,
	INBOX_ITEM_DONE,
	INBOX_ITEM_DISMISSED,
	ASK_CREATED,
	ASK_ANSWERED,
	ASK_EXPIRED,
	ASK_CANCELLED,
	MESSAGE_SCHEDULED,
	MESSAGE_SCHEDULE_EDITED,
	MESSAGE_SCHEDULE_FAILED,
	MESSAGE_SCHEDULE_CANCELLED,
	MESSAGE_POSTED,
] as const;

/** An event about one inbox item: it names the item and the actor whose inbox it is in. */
export type InboxItemEvent =
	| HubEventOf<typeof INBOX_ITEM_CREATED>
	| HubEventOf<typeof INBOX_ITEM_DELIVERED>
	| HubEventOf<typeof INBOX_ITEM_ACKED>
	| HubEventOf<typeof INBOX_ITEM_DONE>
	| HubEventOf<typeof INBOX_ITEM_DISMISSED>;

export function isInboxItemEvent(event: HubEvent): event is InboxItemEvent {
	return (
		isEventOfType(event, INBOX_ITEM_CREATED) ||
		isEventOfType(event, INBOX_ITEM_DELIVERED) ||
		isEventOfType(event, INBOX_ITEM_ACKED) ||
		isEventOfType(event, INBOX_ITEM_DONE) ||
		isEventOfType(event, INBOX_ITEM_DISMISSED)
	);
}

/** An event that closes an ask: it was answered, expired or cancelled. */
export type AskClosedEvent =
	| HubEventOf<typeof ASK_ANSWERED>
	| HubEventOf<typeof ASK_EXPIRED>
	| HubEventOf<typeof ASK_CANCELLED>;

export function isAskClosedEvent(event: HubEvent): event is AskClosedEvent {
	return (
		isEventOfType(event, ASK_ANSWERED) ||
		isEventOfType(event, ASK_EXPIRED) ||
		isEventOfType(event, ASK_CANCELLED)
	);
}
