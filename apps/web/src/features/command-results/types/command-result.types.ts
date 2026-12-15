import type { components } from "@/shared/api/schema.gen";
import type { Reference } from "@/shared/lib/references";
import type { BadgeTone } from "@/shared/ui/badge";
import type { ReferenceTagViewModel } from "@/shared/ui/reference-tag";

/** Where a command's run is (ADR-0038 amendment 2, point 5): the frame shows it before and after the answer. */
export type ResultState = "queued" | "running" | "done" | "failed" | "superseded";

/** A pull request or issue as a reference tag, with the link inside it. */
export interface ResultReference {
	readonly key: string;
	readonly reference: Reference;
	readonly tag: ReferenceTagViewModel;
}

/** What a frame offers in a state: run the command again, copy the result as Markdown, or go to the newer run. */
type ResultActionKey = "runAgain" | "copy" | "newer";

/** The frame: what the hub fills in (the command, who asked, which agent, the subject, the state) and the headline. */
export interface ResultFrameViewModel {
	/** "/review" */
	readonly command: string;
	/** "Review a pull request"; "" when the client doesn't know it (a run someone else started). */
	readonly title: string;
	/** "hub 0.4.0": the extension and the version that ran; null when the hub recorded none. */
	readonly version: string | null;
	/** The pull requests or issues its arguments name, as reference tags. */
	readonly subjects: readonly ResultReference[];
	/** "Asked by Anna · Anna's agent answered · 17:20" */
	readonly meta: string;
	readonly state: ResultState;
	readonly stateLabel: string;
	readonly stateTone: BadgeTone;
	/** The command's declared outcome (a review's verdict), once the agent answered. */
	readonly outcome: { readonly label: string; readonly tone: BadgeTone } | null;
	/** One line from the agent; null until it answers. */
	readonly headline: string | null;
	/** Why it failed (failed only). */
	readonly reason: string | null;
	/** The actions the frame offers in this state. */
	readonly actions: readonly { readonly key: ResultActionKey; readonly label: string }[];
}

/** A row of a `list` element: a line of text, optionally the pull request or issue it is about, and a note (its state). */
export interface ResultListRow {
	readonly key: string;
	readonly text: string;
	readonly reference: ResultReference | null;
	readonly note: string | null;
}

/** One line of a `diff` element, with its numbers on the old and the new side. */
export interface DiffRow {
	readonly key: string;
	readonly kind: "hunk" | "context" | "added" | "removed";
	readonly oldLine: number | null;
	readonly newLine: number | null;
	readonly text: string;
	/** The findings about this line (new side), shown right under it. */
	readonly findings: readonly ResultFinding[];
	/** A hunk's header row: the hunk as Markdown, to quote it in a reply; null on every other row. */
	readonly quote: string | null;
}

export type FindingSeverity = "high" | "medium" | "low";

/** A `finding` element: what the agent found, where, and why it matters. */
export interface ResultFinding {
	readonly key: string;
	readonly severity: FindingSeverity;
	readonly severityLabel: string;
	readonly severityTone: BadgeTone;
	/** "apps/web/src/upload/queue.ts:42" */
	readonly location: string;
	readonly path: string;
	/** The line on the new side it is about. */
	readonly line: number;
	readonly title: string;
	readonly note: string;
	/** The lines it is about as a fenced block, when the agent gave them. */
	readonly excerpt: string | null;
	/** The finding as Markdown, to quote it in a reply. */
	readonly quote: string;
}

/** A `diff` element: one file's hunks the answer is about, with the findings on their lines. */
export interface ResultDiff {
	readonly key: string;
	readonly path: string;
	/** "+12 −3" */
	readonly counts: string;
	readonly rows: readonly DiffRow[];
}

/** The elements of ADR-0038 amendment 2's catalog, as the web draws them. */
export type ResultElement =
	| { readonly kind: "text"; readonly key: string; readonly body: string }
	| { readonly kind: "list"; readonly key: string; readonly rows: readonly ResultListRow[] }
	| {
			readonly kind: "diagram";
			readonly key: string;
			readonly caption: string;
			/** The source as a fenced block (Mermaid or Vega-Lite), drawn as a message draws it. */
			readonly body: string;
	  }
	| {
			readonly kind: "code";
			readonly key: string;
			/** "apps/web/src/upload/queue.ts:40": the file and its first line. */
			readonly location: string;
			/** The lines as a fenced block in their language. */
			readonly body: string;
	  }
	| { readonly kind: "diff"; readonly key: string; readonly diff: ResultDiff }
	| { readonly kind: "finding"; readonly key: string; readonly finding: ResultFinding }
	| {
			readonly kind: "facts";
			readonly key: string;
			readonly title: string | null;
			readonly facts: readonly {
				readonly label: string;
				readonly value: string;
				/** An http(s) link for the value. */
				readonly link?: string | null;
			}[];
	  };

/** A section the command declares (`[commands.output]`), with what the agent put in it. */
export interface ResultSection {
	readonly id: string;
	readonly title: string;
	/** "3" next to the title; empty when the section has no countable rows. */
	readonly count: string;
	readonly elements: readonly ResultElement[];
	/** Shown when the section is empty: "Nothing", or "Waiting for the agent" while it runs. */
	readonly empty: string;
}

/** A whole result: its frame and its sections. */
export interface CommandResultViewModel {
	readonly key: string;
	readonly frame: ResultFrameViewModel;
	readonly sections: readonly ResultSection[];
}

/** How a result's sections are laid out (`[commands.output] layout`): the owner picked columns and tabs (#752). */
export type ResultLayout =
	| { readonly kind: "sections"; readonly sections: readonly ResultSection[] }
	| { readonly kind: "columns"; readonly sections: readonly ResultSection[] }
	| {
			readonly kind: "tabs";
			readonly sections: readonly ResultSection[];
			readonly tabs: readonly { readonly id: string; readonly label: string }[];
			readonly defaultTab: string;
	  };

/** A result card as a message carries it (`command_result@1`): the run it answers, drawn in its layout. */
export interface ResultCardViewModel {
	readonly run: ResultRun;
	readonly result: CommandResultViewModel;
	readonly layout: ResultLayout;
	/** The card's text version, for Copy as Markdown. */
	readonly markdown: string;
}

/** Which run a result answers: enough to tell a newer run of the same command and arguments, and to run it again. */
export interface ResultRun {
	readonly invocationId: string;
	readonly extensionId: string;
	readonly commandId: string;
	readonly args: Readonly<Record<string, string>>;
}

/** The `command_result@1` card's data as the spec has it (ADR-0038 amendment 2); a mapper checks it before use. */
export type ResultCardData = components["schemas"]["CommandResultCardV1"];
export type ResultElementData = components["schemas"]["CommandResultElement"];
export type ResultReferenceData = components["schemas"]["CommandResultCardV1Reference"];

/** A command's result as a specimen: the layout's name, what it is, and the result drawn in it. */
export interface ResultVariant {
	readonly key: string;
	readonly name: string;
	readonly description: string;
	readonly result: CommandResultViewModel;
	readonly layout: ResultLayout;
}

/** The specimens of #752: the frame in every state, then `/standup` in columns and `/review` in tabs. */
export interface CommandResultSpecimens {
	readonly title: string;
	readonly description: string;
	readonly frames: { readonly title: string; readonly results: readonly CommandResultViewModel[] };
	readonly standup: { readonly title: string; readonly variants: readonly ResultVariant[] };
	readonly review: { readonly title: string; readonly variants: readonly ResultVariant[] };
}
