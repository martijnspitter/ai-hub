import { MESSAGE_POSTED } from "@/features/channels";

export const MESSAGE_SCHEDULED = "message.scheduled";
export const MESSAGE_SCHEDULE_EDITED = "message.schedule_edited";
export const MESSAGE_SCHEDULE_CANCELLED = "message.schedule_cancelled";
export const MESSAGE_SCHEDULE_FAILED = "message.schedule_failed";

/**
 * The event types this feature projects; the event stream adapter subscribes to them. The author's own stream carries the
 * four `message.schedule…` events; the sent message is an ordinary `message.posted` with a `scheduled_id`.
 */
export const scheduledMessagesEventTypes = [
	MESSAGE_SCHEDULED,
	MESSAGE_SCHEDULE_EDITED,
	MESSAGE_SCHEDULE_CANCELLED,
	MESSAGE_SCHEDULE_FAILED,
	MESSAGE_POSTED,
] as const;
