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

export interface InboxAskViewModel {
	readonly id: string;
	/** One button per answer it takes. */
	readonly answers: readonly {
		readonly answer: string;
		readonly label: string;
		readonly variant: "primary" | "secondary";
		/** It can't be undone: pressing it asks for a confirmation first (#90). */
		readonly confirm: boolean;
	}[];
	/** The answer you gave that is still on its way to the hub (#292), in words; null when none is. */
	readonly pending: string | null;
	/** Text asks are answered in words: where to do that. */
	readonly textHint: string | null;
	/** The answer waiting for your confirmation, as a question; null when none is. */
	readonly confirming: string | null;
	/** "Add a note" (#406): offered on choice and approve asks only, and not while an answer is on its way; null otherwise. */
	readonly note: {
		readonly open: boolean;
		readonly text: string;
		readonly maxLength: number;
	} | null;
}
