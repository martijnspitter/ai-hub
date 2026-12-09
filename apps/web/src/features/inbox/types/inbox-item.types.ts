import type { AskViewModel } from "@/features/asks";

/** Where an item's thread opens: in its channel, or in its direct conversation. */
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
	readonly target: InboxItemTarget;
	/** The path of its thread: what "open" goes to. */
	readonly path: string;
	/** Items of kind ask: how to answer it here. */
	readonly ask: InboxAskViewModel | null;
}

/** An ask as the inbox item shows it: its answers, its context, its note (drawn by the asks feature). */
export type InboxAskViewModel = AskViewModel;
