import { MESSAGE_POSTED } from "@/features/channels";

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const channelThreadsEventTypes = [MESSAGE_POSTED] as const;
