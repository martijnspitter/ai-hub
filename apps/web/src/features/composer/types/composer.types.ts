import type { Actor } from "@/features/channels";

/** Someone in the org (`list_users`); their agent is `@<handle>/agent`. */
export interface Person {
	readonly id: string;
	readonly handle: string;
	readonly displayName: string;
}

/**
 * What is typed into a composer, and where its suggestions are. The text is the Markdown (ADR-0040); the caret is not an
 * offset into it, because the editor's document is not that string: the composer knows what the editor tells it of the
 * caret (`onCaretText`), which is all `@` and `/` need.
 */
export interface Draft {
	readonly text: string;
	/** The text before the caret in its block, as plain text (`onCaretText`): what `@` and `/` suggestions read. */
	readonly before: string;
	/** The caret is in the first block, the only place `/` offers commands. */
	readonly atStart: boolean;
	/** The highlighted suggestion. */
	readonly active: number;
	/** Where, in `before`, the mention whose suggestions were dismissed (escape) starts; null when none were. */
	readonly dismissedAt: number | null;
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

/** What the input (the Markdown editor, #820) needs to draw: the text, and the suggestions it is the combobox of. */
export interface ComposerInputViewModel {
	readonly text: string;
	readonly label: string;
	readonly disabled: boolean;
	/** The id of the suggestions list the input controls. */
	readonly listboxId: string;
	readonly expanded: boolean;
	/** The id of the highlighted suggestion. */
	readonly activeId: string | undefined;
	/** The id of the line that says the text is too long to send; undefined while it isn't. */
	readonly tooLongId: string | undefined;
}
