import { createToken } from "@/core/di/container";
import type {
	EditScheduledInput,
	ScheduledMessage,
	ScheduleInput,
} from "../types/scheduled-message.types";

/**
 * What the scheduled-messages feature asks of the hub (#309). The API this will call (`post_message` and
 * `reply_to_thread` with `send_at`, `list_scheduled_messages`, `edit_scheduled_message`, `cancel_scheduled_message`,
 * `send_scheduled_message_now`) is not in the web yet: until the wiring brief lands, `createInMemoryScheduledMessagesAdapter`
 * stands in, and the commands, slice, use cases and views above it are what they will be.
 */
export interface IScheduledMessagesAdapter {
	/** Your own pending messages (`list_scheduled_messages`). */
	list(): Promise<ScheduledMessage[]>;
	/** Holds a message for later (`post_message` / `reply_to_thread` with `send_at`, 202). */
	schedule(input: ScheduleInput, key: string): Promise<ScheduledMessage>;
	/** Changes the text and/or the time (`edit_scheduled_message`). */
	edit(input: EditScheduledInput): Promise<ScheduledMessage>;
	/** Drops it, its text with it (`cancel_scheduled_message`). */
	cancel(id: string): Promise<void>;
	/** Posts it now, as you (`send_scheduled_message_now`). */
	sendNow(id: string): Promise<void>;
}

export const ScheduledMessagesAdapterToken = createToken<IScheduledMessagesAdapter>(
	"ScheduledMessagesAdapter",
);
