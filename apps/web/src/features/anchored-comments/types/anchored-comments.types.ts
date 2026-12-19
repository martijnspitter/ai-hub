// The model of anchored comments (#444, docs/design/diff-view.md §6): what a person picked in a diff to comment on, the
// one command that asks about it, and the view models of the box, the inline threads and the quote in a thread.

import type { CommandFailure } from "@/core/commands/command";
import type { DiffLineRef } from "@/features/diff-code";

/** What is picked in a diff: a line or a range of lines on one side of one file (inside one hunk), or a whole hunk. */
export type DiffSelection =
	| {
			readonly kind: "lines";
			readonly path: string;
			/** The hunk the lines are in, as an anchor names it: a range never leaves its hunk. */
			readonly hunk: string;
			readonly side: "old" | "new";
			/** Where the pick started and where it was extended to (shift): either may be the lower number. */
			readonly from: number;
			readonly to: number;
	  }
	| { readonly kind: "hunk"; readonly path: string; readonly hunk: string };

/** What a person has done towards a comment on one diff, in this browser. */
export interface DiffCommentState {
	readonly selection: DiffSelection | null;
	/** The comment box is open under the selection. */
	readonly open: boolean;
	readonly draft: string;
	/** The focus is in the box's field: what `⌘↵` and `Esc` there mean is the box's, not the thread composer's. */
	readonly boxFocused: boolean;
	readonly status: "idle" | "sending" | "failed";
	/** Why the hub refused the last attempt; null unless `failed`. */
	readonly failure: CommandFailure | null;
}

export const initialDiffComment: DiffCommentState = {
	selection: null,
	open: false,
	draft: "",
	boxFocused: false,
	status: "idle",
	failure: null,
};

/** The `change_diff_comment` payload's change: one step of choosing what to comment on and writing it. */
export type DiffCommentChange =
	| {
			readonly kind: "select";
			readonly path: string;
			readonly hunk: string;
			readonly ref: DiffLineRef;
			readonly extend: boolean;
	  }
	| { readonly kind: "selectHunk"; readonly path: string; readonly hunk: string }
	| { readonly kind: "open" }
	| { readonly kind: "edit"; readonly draft: string }
	/** The focus entered or left the box. */
	| { readonly kind: "focus"; readonly focused: boolean }
	/** Gives the selection, the box and the draft up. */
	| { readonly kind: "cancel" };

export interface DiffCommentChangePayload {
	readonly diffId: string;
	readonly change: DiffCommentChange;
}

/** What a question or a comment is about. */
export type AskSubject =
	| { readonly kind: "message"; readonly messageId: string }
	| {
			readonly kind: "diff";
			readonly diffId: string;
			readonly path: string;
			readonly side?: "old" | "new";
			readonly line?: number;
			readonly endLine?: number;
			readonly hunk?: string;
	  };

/** `ask_agent_about`: who is asked. `me` is your own agent (`to` left out), `nobody` a plain comment (`to: null`). */
export interface AskAgentAboutInput {
	readonly subject: AskSubject;
	readonly body: string;
	readonly to: "me" | "nobody";
	/** Where to post; the subject's own thread when left out. */
	readonly threadId?: string;
	/** Where the thread lives, for a caller that wants it opened once the question is posted (`withThenOpen`). */
	readonly threadPath?: string;
}

// --- View models ---------------------------------------------------------------------------------------------------

/** One comment under a line. */
export interface InlineCommentViewModel {
	readonly id: string;
	readonly author: string;
	readonly agent: boolean;
	readonly time: string;
	readonly body: string;
}

/** The comments on one place (a line, a range or a hunk), in the order they were posted: a question and the answer to it. */
export interface InlineThreadViewModel {
	readonly key: string;
	/** "Line 9", "Lines 9–12 (old)", "Hunk −14,9 +14,17". */
	readonly label: string;
	readonly comments: readonly InlineCommentViewModel[];
}

/** "1 comment on v1": the same line, with the same text, in an older version. It stays on its version; the link goes there. */
export interface OlderCommentsViewModel {
	readonly key: string;
	readonly text: string;
	readonly href: string;
}

export interface CommentBoxViewModel {
	/** "Comment on lines 9–12 of src/jobs/retry.ts". */
	readonly title: string;
	readonly draft: string;
	readonly sending: boolean;
	/** What the hub refused, in words, with its hint; empty unless it did. */
	readonly error: string;
	/** A plain comment needs words; asking your agent doesn't ("Please explain this."). */
	readonly canComment: boolean;
}

/** What is under a line (or under a hunk's `@@`). */
export interface PlaceCommentsViewModel {
	readonly box: CommentBoxViewModel | null;
	readonly threads: readonly InlineThreadViewModel[];
	readonly older: readonly OlderCommentsViewModel[];
}

/** A comment of an older version whose line is not the same now: listed, not placed. */
export interface OutdatedThreadViewModel extends InlineThreadViewModel {
	/** "src/jobs/retry.ts · v1". */
	readonly where: string;
	readonly href: string;
}

export interface DiffCommentsViewModel {
	/** By place (`lineKey`, `hunkKey`). */
	readonly at: Readonly<Record<string, PlaceCommentsViewModel>>;
	/** "Outdated · 2"; empty without any. */
	readonly outdatedTitle: string;
	readonly outdated: readonly OutdatedThreadViewModel[];
}

export const noComments: DiffCommentsViewModel = { at: {}, outdatedTitle: "", outdated: [] };

/** What the diff view's controls call to pick a place and write about it. */
export interface DiffCommentHandlers {
	readonly onSelectLine: (path: string, hunk: string, ref: DiffLineRef, extend: boolean) => void;
	readonly onSelectHunk: (path: string, hunk: string) => void;
	readonly onChangeDraft: (draft: string) => void;
	/** The focus entered or left the comment box. */
	readonly onFocusBox: (focused: boolean) => void;
	/** "Ask my agent about this", `⌘↵`. */
	readonly onAsk: () => void;
	/** "Comment": no mention, wakes nobody. */
	readonly onComment: () => void;
	readonly onCancel: () => void;
}

/** The quote above an anchored message in a thread (the rows the anchor points at). */
export interface QuoteViewModel {
	/** "src/jobs/retry.ts". */
	readonly path: string;
	/** "Line 9", "Lines 9–12", "Hunk −14,9 +14,17". */
	readonly label: string;
	readonly rows: readonly QuoteRowViewModel[];
	/** "12 more rows are not quoted"; empty unless it was cut short. */
	readonly more: string;
	/** "Some rows are not shown: they hold what a message may not"; empty unless rows were withheld. */
	readonly withheld: string;
	/** Opens the diff at the line; null where the thread's own place is unknown. */
	readonly href: string | null;
}

export interface QuoteRowViewModel {
	readonly key: string;
	readonly kind: "added" | "removed" | "context";
	/** `+`, `−` or empty, so a row is never told apart by colour alone. */
	readonly sign: "+" | "−" | "";
	readonly number: string;
	readonly text: string;
	readonly withheld: boolean;
}
