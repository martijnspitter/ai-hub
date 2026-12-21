import type { Actor } from "@/features/channels";

/** Someone in the org (`list_users`); their agent is `@<handle>/agent`. */
export interface Person {
	readonly id: string;
	readonly handle: string;
	readonly displayName: string;
}

/** What is typed into a composer, and where its caret and suggestions are. */
export interface Draft {
	readonly text: string;
	readonly caret: number;
	/** The highlighted suggestion. */
	readonly active: number;
	/** Where the mention whose suggestions were dismissed (escape) starts; null when none were. */
	readonly dismissedAt: number | null;
	/** Where to put the caret once a completed mention has rendered; null otherwise. */
	readonly caretAfterRender: number | null;
	/** "Reply without answering" (#271): the reply doesn't answer the open text ask it would. */
	readonly withoutAnswer: boolean;
}

/** Who the composer writes as (the signed-in person, always) and the handle of their own agent. */
export interface ComposerMe {
	readonly actor: Actor;
	readonly agentHandle: string;
}

/**
 * Where a message goes: a channel (by id), a direct conversation, or the conversation with your own agent, which is
 * started (with `partnerHandle`) by its first message.
 */
export type SendTarget =
	| { readonly kind: "channel"; readonly channelId: string }
	| { readonly kind: "direct"; readonly conversationId: string }
	| {
			readonly kind: "self";
			readonly conversationId: string | null;
			readonly partnerHandle: string;
	  };

/** What the input (a textarea today, #820's editor next) needs to draw: the text, and the suggestions it is the combobox of. */
export interface ComposerInputViewModel {
	readonly text: string;
	readonly label: string;
	readonly disabled: boolean;
	/** Where to put the caret once a completed mention has rendered; null otherwise. */
	readonly caretAfterRender: number | null;
	/** The id of the suggestions list the input controls. */
	readonly listboxId: string;
	readonly expanded: boolean;
	/** The id of the highlighted suggestion. */
	readonly activeId: string | undefined;
}
