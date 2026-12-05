import type { Message } from "@/features/channels";

export type InboxItemKind = "mention" | "dm" | "reply" | "ask" | "follow" | "confused";
export type AskKind = "text" | "choice" | "approve" | "wake";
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
}
/** An open text ask for you in a thread: replying there answers it (#271). */
export interface ThreadTextAsk {
	readonly askId: string;
	/** The question, posted as this message. */
	readonly messageId: string;
}
export type InboxItemState = "pending" | "delivered" | "acked" | "done" | "dismissed";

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
}

/** Payload of `inbox.item_created` (apps/hub/internal/server/modules/inbox/domain.ItemCreated). */
/** An inbox item as the inbox shows it, with where it is. */
export interface InboxRecord {
	readonly item: InboxItem;
	/** The channel's name when the item is in a channel; null for a direct conversation. */
	readonly channelName: string | null;
}

export interface InboxItemCreatedPayload {
	readonly item_id: string;
	readonly recipient_id: string;
	readonly kind: InboxItemKind;
	readonly message_id: string;
	readonly thread_id: string;
	readonly space_id: string;
}

/** Payload of `inbox.item_delivered`, `inbox.item_acked`, `inbox.item_done` and `inbox.item_dismissed`. */
export interface InboxItemChangedPayload {
	readonly item_id: string;
	readonly recipient_id: string;
}

/** Payload of `ask.created` (apps/hub/internal/server/modules/asks/domain.AskCreated), the part the inbox shows. */
export interface AskCreatedPayload {
	readonly ask_id: string;
	readonly kind: AskKind;
	readonly options?: readonly string[];
	readonly message_id: string;
	readonly irreversible?: boolean;
}

/** Payload of `ask.answered`, `ask.expired` and `ask.cancelled`. */
export interface AskClosedPayload {
	readonly ask_id: string;
	readonly message_id: string;
}

/** An answer that can't be undone, waiting for confirmation (#90): from an inbox item (its id) or a chat's card (null). */
export interface AskConfirmation {
	readonly itemId: string | null;
	readonly askId: string;
	readonly answer: string;
}
