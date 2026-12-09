import type { CardViewModel } from "@/features/cards";
import type { AuthorViewModel } from "./author.types";

/** A message as the views show it, with provenance like `hub read`: author (@handle) · harness · repo · label · time. */
export interface MessageViewModel {
	readonly id: string;
	/** Who wrote it: me, my agent, another person, another person's agent, or the hub (#160, ADR-0027). */
	readonly author: AuthorViewModel;
	/** Harness and session label, e.g. "claude-code · #13 agent CLI"; empty for messages without provenance. */
	readonly provenance: string;
	readonly time: string;
	/** It continues the message before it (same author, minutes apart): it shares that message's header (#159). */
	readonly continued: boolean;
	/** "edited 10:40" once the message was edited (#87); otherwise null. */
	readonly edited: string | null;
	readonly body: string;
	/** The ids of the people and agents it mentions; an event line shows the agent it is for (#646). */
	readonly mentions: readonly string[];
	/** The ask it answers (#387); null for every other message. */
	readonly answer: AnswerLineViewModel | null;
	/** The cards this client draws, below the body; others are left out (the body stands for them). */
	readonly cards: readonly CardViewModel[];
	/** For a deleted message, its tombstone instead of a body and cards: "Message deleted by Bob · …"; otherwise null. */
	readonly deleted: string | null;
	/** The emoji on it with counts, in the order each was first used (#359); empty when there are none. */
	readonly reactions: readonly ReactionChipViewModel[];
	/** The reactions to choose from; empty for a deleted message, which can't be reacted to. */
	readonly choices: readonly ReactionChoiceViewModel[];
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

/** One emoji on a message: how many, whether you reacted, and who (the hover text and the screen reader's name). */
export interface ReactionChipViewModel {
	readonly emoji: string;
	readonly count: number;
	readonly mine: boolean;
	/** "👍 2: You, Bob": the button's accessible name. */
	readonly label: string;
	/** "You and Bob reacted with 👍"-style text shown on hover and focus. */
	readonly who: string;
}

/** One reaction in the picker; `mine` says choosing it takes your reaction back. */
export interface ReactionChoiceViewModel {
	readonly emoji: string;
	readonly mine: boolean;
	/** "👍 ok". */
	readonly label: string;
}

/** What a message's reactions can do (the thread's handlers; the timeline shows none). */
export interface ReactionHandlers {
	/** Choosing or clicking an emoji: adds your reaction, or takes it back when `mine`. */
	readonly onReact: (messageId: string, emoji: string, mine: boolean) => void;
	/** `r` or the "React" button: opens the picker on that message. */
	readonly onPick: (messageId: string) => void;
	readonly onClosePicker: () => void;
	/** The pointer or focus is on a message: it is the one `r` reacts to. */
	readonly onFocusMessage: (messageId: string) => void;
}

/** A message on its way, or one the hub refused (with its problem: what went wrong and how to fix it). */
export interface PendingMessageViewModel {
	readonly clientId: string;
	readonly author: AuthorViewModel;
	readonly body: string;
	readonly failed: boolean;
	/** "Sending…", or the problem in words. */
	readonly status: string;
	readonly code: string | null;
	readonly hint: string | null;
}
