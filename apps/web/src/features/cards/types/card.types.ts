import type { AskContextViewModel, AskDetails } from "@/features/asks";
import type { DesignCardEntry } from "@/features/designs";
import type { DiffCardViewModel } from "@/features/diff-card";
import type { Reference } from "@/shared/lib/references";
import type { BadgeTone } from "@/shared/ui/badge";
import type { ReferenceTagViewModel } from "@/shared/ui/reference-tag";

/** One labelled value of a facts card; `link` is an http(s) URL or null. */
export interface FactsRowViewModel {
	readonly key: string;
	readonly label: string;
	readonly value: string;
	readonly link: string | null;
}

/**
 * The cards this client draws, by catalog entry (ADR-0026). A card whose type@version it doesn't know, or whose data
 * doesn't have the expected shape, isn't listed: the message body stands for it.
 */
export type CardViewModel =
	| {
			readonly kind: "facts@1";
			readonly key: string;
			readonly title: string | null;
			readonly rows: readonly FactsRowViewModel[];
	  }
	| {
			readonly kind: "link@1";
			readonly key: string;
			/** What it is in words, e.g. "Pull request". */
			readonly linkKind: string;
			/** e.g. "acme/web-app#42"; empty when the card doesn't say. */
			readonly where: string;
			readonly title: string;
			readonly url: string;
			readonly state: { readonly label: string; readonly tone: BadgeTone } | null;
	  }
	| {
			readonly kind: "table@1";
			readonly key: string;
			readonly caption: string | null;
			readonly columns: readonly string[];
			readonly rows: readonly { readonly key: string; readonly cells: readonly string[] }[];
	  }
	| {
			readonly kind: "chart@1";
			readonly key: string;
			readonly title: string | null;
			readonly summary: string;
			/** The Vega-Lite spec as JSON, checked again (inline data only) when it is drawn. */
			readonly spec: string;
	  }
	| {
			/** A command's result (#752): drawn from its message by the command-runs feature, live, with its actions. */
			readonly kind: "command_result@1";
			readonly key: string;
			readonly messageId: string;
			/** The headline: what stands in for a card that can't be drawn. */
			readonly body: string;
	  }
	| {
			/** A diff of the thread (ADR-0036, #443): a summary and the way into the panel, drawn by the diffs feature. */
			readonly kind: "diff@1";
			readonly key: string;
			readonly card: DiffCardViewModel;
	  }
	| {
			/** One to three designs of the thread (ADR-0039, #786), drawn as live previews by the designs feature. */
			readonly kind: "design@1";
			readonly key: string;
			readonly entries: readonly DesignCardEntry[];
	  }
	| ExternalEventCardViewModel
	| ApprovalCardViewModel
	| HandoffCardViewModel
	| {
			/** A retired card (#548): one quiet line that leads to the thread's Overview. */
			readonly kind: "status@1";
			readonly key: string;
			/** The thread with `?panel=overview`; null where the thread isn't known (the line is then plain text). */
			readonly overviewHref: string | null;
	  };

/**
 * The `approval@1` card (#90): an ask the hub shows with buttons. Buttons only for the people asked while it is open
 * (the hub decides again when one is pressed); an answer that can't be undone asks for a confirmation first.
 */
export interface ApprovalCardViewModel {
	readonly kind: "approval@1";
	readonly key: string;
	readonly askId: string;
	/** "Waiting for an answer", "Approved", "Expired"… and its tone. */
	readonly state: { readonly label: string; readonly tone: BadgeTone };
	/** "Anna's agent asks Anna". */
	readonly asked: string;
	/** What happens: the asker's words ("Anna's agent says: …"), or the hub's for a wake-up; null without. */
	readonly consequence: string | null;
	/** The answer buttons, for you only while it is open; empty otherwise. */
	readonly options: readonly ApprovalOptionViewModel[];
	/** Open: who it waits for and until when; answered: who answered what, when; expired: that nobody did. */
	readonly status: string;
	/** The answer waiting for your confirmation, as a question; null when none is. */
	readonly confirming: string | null;
	/** "Add a note" (#406): offered to you on an open choice or approve ask only; null otherwise. */
	readonly note: ApprovalNoteViewModel | null;
	/** The note the answer came with (#734), Markdown, once answered; null without one or once its answer is deleted. */
	readonly answerNote: string | null;
	/** What the asker handed over to decide it (#609, #621); null for asks that carry nothing (people's asks). */
	readonly askContext: AskContextViewModel | null;
}

interface ApprovalNoteViewModel {
	/** The field is open (after "Add a note"). */
	readonly open: boolean;
	readonly text: string;
	readonly maxLength: number;
}

export interface ApprovalOptionViewModel {
	readonly answer: string;
	readonly label: string;
	readonly variant: "primary" | "secondary";
	/** It can't be undone: pressing it asks for a confirmation first. */
	readonly confirm: boolean;
}

/** What an approval card's buttons call: answer (or ask to confirm first), confirm, or cancel the confirmation. */
export interface ApprovalHandlers {
	readonly onAnswer: (askId: string, answer: string, confirm: boolean, note?: string) => void;
	readonly onOpenNote: (askId: string) => void;
	readonly onChangeNote: (askId: string, text: string) => void;
	readonly onConfirmAnswer: () => void;
	readonly onCancelAnswer: () => void;
	/** Opens or closes the context of an ask (#621): `expanded` is how it is now. */
	readonly onToggleContext: (askId: string, expanded: boolean) => void;
}

/** What drawing cards needs beyond their data: who is looking, and an answer waiting for confirmation. */
export interface CardContext {
	readonly meId: string | null;
	readonly confirming: { readonly askId: string; readonly answer: string } | null;
	/** Answers given and not yet answered by the hub (#292), by ask: the answer the person gave. */
	readonly pending: Readonly<Record<string, string>>;
	/** The notes being written for asks (#406), by ask. */
	readonly notes: Readonly<Record<string, { readonly open: boolean; readonly text: string }>>;
	/** What agents handed over with asks (#609), by ask; an ask without an entry carries nothing. */
	readonly details: Readonly<Record<string, AskDetails>>;
	/** The asks whose context is open (#621), by ask. */
	readonly expanded: Readonly<Record<string, true>>;
	/** The notes answers came with (#734), by ask; absent: none known. */
	readonly answerNotes?: Readonly<Record<string, string>>;
	/** A narrow screen: an open context is a sheet. */
	readonly narrow: boolean;
}

/** One step of a handoff card: where the handoff has been and is. */
export interface HandoffStepViewModel {
	readonly key: string;
	readonly label: string;
	/** `done`: passed; `current`: where it stands; `pending`: still to come; `failed`: ended there without success. */
	readonly status: "done" | "current" | "pending" | "failed";
}

/**
 * The `handoff@1` card (#187): a handoff the hub follows in its thread, updated in place as it moves from requested to
 * accepted, working and done or failed. No buttons: the agent's owner answers on their own approval card.
 */
interface HandoffCardViewModel {
	readonly kind: "handoff@1";
	readonly key: string;
	readonly handoffId: string;
	/** "Waiting for the owner", "Working", "Done"… and its tone. */
	readonly state: { readonly label: string; readonly tone: BadgeTone };
	/** "Anna asks Bob's agent". */
	readonly title: string;
	readonly what: string;
	readonly repo: string | null;
	/** How the owner accepted it ("Work", "Plan first: talk only"); null before. */
	readonly mode: string | null;
	readonly steps: readonly HandoffStepViewModel[];
	/** What was done, or why it failed; null without. */
	readonly summary: string | null;
	/** The pull request: only an http(s) URL, null otherwise. */
	readonly pullRequest: string | null;
}

/**
 * The `external_event@1` card (#636, ADR-0037 decision 2): an event line the hub adds to a thread when a pull request or
 * issue it references changes. Marked with its source, never drawn as a person's message; the outside system's text
 * (`title`) is data.
 */
interface ExternalEventCardViewModel {
	readonly kind: "external_event@1";
	readonly key: string;
	/** "GitHub". */
	readonly source: string;
	/** The glyph before a line without a tag (a Linear comment): a pull request's, or an issue's. */
	readonly icon: "pullRequest" | "issue";
	/** "GitHub · merged", "GitHub · CI failed", "Linear · moved to"; "Linear · anna commented on ENG-1234" for a comment. */
	readonly line: string;
	/** The item as one reference tag, its state now and a finished CI's outcome (#729). Null for a Linear comment. */
	readonly tag: ExternalEventTag | null;
	/** A Linear comment (#643): its text in full, as data, and what to say about it; null for any other entry. */
	readonly comment: {
		/** Null when the comment held a secret (`withheld` says so) or had no text. */
		readonly body: string | null;
		readonly withheld: string | null;
		/** "edited": the comment changed after it was posted; null otherwise. */
		readonly edited: string | null;
	} | null;
	/**
	 * The item's title as a line under the entry: only a Linear comment's (it has no tag); any other entry's title is in its
	 * tag (#835). Null when it held a secret (`titleWithheld`) or the card has none.
	 */
	readonly title: string | null;
	/** "withheld: secret detected" in place of the title; null otherwise. */
	readonly withheld: string | null;
	/** The item's page: only an http(s) URL, null otherwise. */
	readonly url: string | null;
}

/** The item an event line is about, as one reference tag (#729): its label, its link and what the tag shows. */
export interface ExternalEventTag {
	/** The item's page, an http(s) URL; null without. */
	readonly url: string | null;
	/** The link, opened through the app like a link in a message; null without a page. */
	readonly reference: Reference | null;
	readonly view: ReferenceTagViewModel;
}

/** An event line of a thread (#636): the message that carries an `external_event@1` card, and the cards it draws. */
export interface EventLineViewModel {
	readonly id: string;
	/** The ids of whom the hub's notice mentions: the agent a finished CI is for (#646). */
	readonly mentions: readonly string[];
	readonly cards: readonly CardViewModel[];
}

/**
 * A row of a thread's list: a message, or the run of event lines that follow each other (#636). A run of
 * `EVENT_FOLD_AT` or more is `folded`: one line ("5 events from GitHub") that opens them.
 */
export type EventRunRow<T extends EventLineViewModel> =
	| { readonly kind: "message"; readonly message: T }
	| {
			readonly kind: "events";
			readonly key: string;
			readonly folded: boolean;
			readonly label: string;
			readonly lines: readonly T[];
	  };
