export const INBOX_ITEM_CREATED = "inbox.item_created";
export const INBOX_ITEM_DELIVERED = "inbox.item_delivered";
export const INBOX_ITEM_ACKED = "inbox.item_acked";
export const INBOX_ITEM_DONE = "inbox.item_done";
export const INBOX_ITEM_DISMISSED = "inbox.item_dismissed";

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const inboxEventTypes = [
	INBOX_ITEM_CREATED,
	INBOX_ITEM_DELIVERED,
	INBOX_ITEM_ACKED,
	INBOX_ITEM_DONE,
	INBOX_ITEM_DISMISSED,
] as const;
