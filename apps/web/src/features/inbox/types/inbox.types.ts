import type { AskDetails } from "@/features/asks";
import type { Message } from "@/features/channels";

export type InboxItemKind =
	| "mention"
	| "dm"
	| "reply"
	| "ask"
	| "follow"
	| "confused"
	| "scheduled_message_failed";
type AskKind = "text" | "choice" | "approve" | "wake";
export type AskState = "open" | "answered" | "expired" | "cancelled";

/** An ask (a question that waits for your answer, #12), as the inbox shows it on its item. */
export interface InboxAsk {
	readonly id: string;
	readonly kind: AskKind;
	readonly state: AskState;
	/** The answers it takes (`approve`, `approve_talk`, `approve_thread`, `deny`, or a choice's options); empty for text asks. */
	readonly options: readonly string[];
	/** The question, posted as this message. */
	readonly messageId: string;
	/** Answering it (other than deny) can't be undone: it is confirmed first (#90). */
	readonly irreversible: boolean;
	/** What an agent handed over to decide it (#609); null when it handed over nothing (a person's ask). */
	readonly detail: AskDetails | null;
}

/**
 * A scheduled message the hub could not post (#309), as an item of kind `scheduled_message_failed` shows it. It points at the
 * scheduled message, not at a message: nothing was posted.
 */
export interface InboxScheduled {
	readonly id: string;
	/** A new thread in the space, or a reply in `threadId`. */
	readonly kind: "new_thread" | "reply";
	/** What it said; empty once cancelled or while the hub's event has not been followed by a read. */
	readonly body: string;
	/** A problem code of the write it would have been, or `schedule_overdue`; empty while not known. */
	readonly failureCode: string;
	readonly failureMessage: string;
}

/** An open text ask for you in a thread: replying there answers it (#271). */
export interface ThreadTextAsk {
	readonly askId: string;
	/** The question, posted as this message. */
	readonly messageId: string;
}
type InboxItemState = "pending" | "delivered" | "acked" | "done" | "dismissed";

/** Something that needs your attention: an ask, a message that mentions you, a direct message, or a reply. */
export interface InboxItem {
	readonly id: string;
	readonly kind: InboxItemKind;
	readonly state: InboxItemState;
	readonly messageId: string;
	readonly threadId: string;
	/** The space (channel or direct conversation) the message is in. */
	readonly spaceId: string;
	readonly createdAt: string;
	/** Embedded by `list_inbox`; items that arrive as events find their message in the messages projection. */
	readonly message: Message | null;
	/** Items of kind ask: embedded by `list_inbox`; items that arrive as events find it in the asks projection. */
	readonly ask: InboxAsk | null;
	/** Items of kind scheduled_message_failed: the scheduled message's id, from the item's own event or `list_inbox`. */
	readonly scheduledId: string;
	/** Embedded by `list_inbox`; items that arrive as events find it in the scheduled projection (`scheduledNotes`). */
	readonly scheduled: InboxScheduled | null;
}

/** Payload of `inbox.item_created` (apps/hub/internal/server/modules/inbox/domain.ItemCreated). */
/** An inbox item as the inbox shows it, with where it is. */
export interface InboxRecord {
	readonly item: InboxItem;
	/** The channel's name when the item is in a channel; null for a direct conversation. */
	readonly channelName: string | null;
}

/** The note being written for an ask (#406): whether its field is open, and what is typed. */
export interface AskNoteDraft {
	readonly open: boolean;
	readonly text: string;
}

/** The longest note the hub takes (#406). */
export const askNoteMaxLength = 4000;

/** An answer that can't be undone, waiting for confirmation (#90): from an inbox item (its id) or a chat's card (null). */
export interface AskConfirmation {
	readonly itemId: string | null;
	readonly askId: string;
	readonly answer: string;
	/** The note typed for it (#406), kept with the answer through its confirmation; empty without. */
	readonly note?: string;
}
