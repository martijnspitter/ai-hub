import type { Message } from "@/features/channels";

export type InboxItemKind = "mention" | "dm" | "reply";
export type InboxItemState = "pending" | "delivered" | "acked" | "done" | "dismissed";

/** Something that needs your attention: a message that mentions you, a direct message, or a reply. */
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
}

/** Payload of `inbox.item_created` (internal/modules/inbox/domain.ItemCreated). */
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
