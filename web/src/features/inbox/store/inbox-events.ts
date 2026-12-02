export const INBOX_ITEM_CREATED = "inbox.item_created";
export const INBOX_ITEM_DELIVERED = "inbox.item_delivered";
export const INBOX_ITEM_ACKED = "inbox.item_acked";
export const INBOX_ITEM_DONE = "inbox.item_done";
export const INBOX_ITEM_DISMISSED = "inbox.item_dismissed";
export const ASK_CREATED = "ask.created";
export const ASK_ANSWERED = "ask.answered";
export const ASK_EXPIRED = "ask.expired";
export const ASK_CANCELLED = "ask.cancelled";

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
] as const;
