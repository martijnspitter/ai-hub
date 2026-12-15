import type { AskViewModel } from "@/features/asks";
import type { IconName } from "@/shared/ui/icon";

/** Where an item's thread opens (or, for a scheduled message that wasn't posted, would have): in its channel, or in its direct conversation. */
type InboxItemTarget =
	| { readonly kind: "channel"; readonly channel: string; readonly threadId: string }
	| { readonly kind: "direct"; readonly conversationId: string; readonly threadId: string };

export interface InboxItemViewModel {
	readonly id: string;
	readonly why: string;
	readonly author: string;
	readonly where: string;
	readonly time: string;
	/** Markdown; empty while the message is unknown. */
	readonly body: string;
	/** Items that say a scheduled message wasn't posted (#309): why, in plain words. */
	readonly reason: string | null;
	/** An icon before the title, for the items that need one; null for the rest. */
	readonly icon: IconName | null;
	/** What the button that opens the item says: its thread, or the Scheduled list. */
	readonly openLabel: string;
	readonly target: InboxItemTarget;
	/** The path of its thread, or of the Scheduled list: what "open" goes to. */
	readonly path: string;
	/** Items of kind ask: how to answer it here. */
	readonly ask: InboxAskViewModel | null;
}

/** An ask as the inbox item shows it: its answers, its context, its note (drawn by the asks feature). */
export type InboxAskViewModel = AskViewModel;
