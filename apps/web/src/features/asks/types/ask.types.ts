/**
 * The context of an ask, folded or open (#621): the recommendation always (one line while folded), and once open the
 * context and each option with what choosing it means. Open on a narrow screen it is a sheet with the answers pinned.
 */
export interface AskContextViewModel {
	readonly askId: string;
	readonly expanded: boolean;
	/** Narrow screen: open, it is a sheet with the options pinned at the bottom; otherwise inline in the card. */
	readonly sheet: boolean;
	/** Markdown; null when the asker gave none. */
	readonly recommendation: string | null;
	/** Markdown; null when the asker gave none. */
	readonly context: string | null;
	/** What choosing each option means (Markdown), in the options' order. */
	readonly options: readonly {
		readonly key: string;
		readonly label: string;
		readonly analysis: string;
	}[];
	/** The quiet line saying why no diagram or code comes with it ("No diagram or code: …"); null when the asker didn't say. */
	readonly noCodeReason: string | null;
}

/** What an agent handed over with an ask (#609), as the card needs it; the inbox's projection has it by ask. */
export interface AskDetails {
	readonly context: string | null;
	readonly analyses: { readonly option: string; readonly analysis: string }[];
	readonly recommendation: string | null;
	readonly noCodeReason: string | null;
}

/** What `get_ask` says about an ask for its card: what it carries (#621), and the note its answer came with (#734). */
export interface AskRead {
	/** Null: it carries nothing, or you may not read it. */
	readonly details: AskDetails | null;
	/** Null: not answered, answered without a note, or its answer message was deleted. */
	readonly answerNote: {
		readonly note: string;
		/** Where the answer is (the ask's thread) and who gave it: deleting that message takes the note with it. */
		readonly threadId: string;
		readonly answeredBy: string;
	} | null;
}

/** An ask to answer, on its inbox item (#12): what to show and which answers it takes. */
export interface AskViewModel {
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
	/** What the asker handed over (#609, #621): foldable; null for an ask that carries nothing. */
	readonly context: AskContextViewModel | null;
}

/** The fields an ask resource and the `ask.created` event share; the event leaves out what the asker left out. */
interface AskDetailFields {
	readonly context?: string | null | undefined;
	readonly analyses?: readonly { readonly option: string; readonly analysis: string }[] | undefined;
	readonly recommendation?: string | null | undefined;
	readonly no_code_reason?: string | null | undefined;
}

/** The detail of an ask from its fields; null when the asker handed over nothing (people's asks). */
export function toAskDetail(fields: AskDetailFields): AskDetails | null {
	const detail: AskDetails = {
		context: fields.context || null,
		analyses: (fields.analyses ?? []).map(({ option, analysis }) => ({ option, analysis })),
		recommendation: fields.recommendation || null,
		noCodeReason: fields.no_code_reason || null,
	};
	return detail.context || detail.analyses.length > 0 || detail.recommendation ? detail : null;
}

/**
 * How a message shows the ask it answers: `line` replaces the body with "↳ answer to <question>: <label>", `reply`
 * keeps the body (the person's own words) under a small "answers <question>" link.
 */
export interface AnswerLineViewModel {
	readonly mode: "line" | "reply";
	/** The question on one line, truncated; empty when its message was deleted. */
	readonly question: string;
	/** The answer as a reader sees it: an option's label, "Approved", or the text. */
	readonly label: string;
	/** The note the answer came with (#406), Markdown, shown under the choice; null without (and for a reply). */
	readonly note: string | null;
	/** Where the question's card is (the thread at that message); empty when there is none to go to. */
	readonly path: string;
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
