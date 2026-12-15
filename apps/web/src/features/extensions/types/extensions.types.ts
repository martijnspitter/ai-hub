import type { ReferenceTagViewModel } from "@/shared/ui/reference-tag";

/** An argument of a command, as its manifest declares it (`list_commands`, ADR-0038). */
export interface CatalogArg {
	readonly id: string;
	readonly title: string;
	readonly description: string;
	/** `reference` (#732): one of the thread's pull requests or issues, or one typed as `owner/repo#12`, `#12` or a URL. */
	readonly type: "string" | "integer" | "boolean" | "choice" | "reference";
	readonly required: boolean;
	/** "" when the argument has none. */
	readonly default: string;
	readonly options: string[];
	/** What a `reference` takes: `pull_request`, `issue`; empty is both. */
	readonly kinds: string[];
}

/**
 * Where a command comes from (ADR-0038 amendment 1): `hub`, the hub's own commands every member has; `linked`, an
 * extension the person linked from their machine.
 */
export type CommandSource = "hub" | "linked";

/** A command the person can run: one of the hub's, or what their linked extensions declare (glossary: Command). */
export interface CatalogCommand {
	readonly extensionId: string;
	readonly extensionName: string;
	readonly source: CommandSource;
	readonly id: string;
	readonly title: string;
	readonly description: string;
	readonly effects: "read" | "write";
	readonly args: CatalogArg[];
	/**
	 * The Markdown a hub command's agent follows (`source: hub`, placeholders as written), so anyone can read it before
	 * running it; "" for a linked command, whose prompt stays on its machine.
	 */
	readonly prompt: string;
}

type InvocationState = "queued" | "running" | "done" | "failed";

/** A pull request or issue an invocation's `reference` argument names (#732), as the hub resolved it. */
interface InvocationReference {
	readonly kind: string;
	readonly label: string;
	readonly url: string;
	readonly state: string;
}

/** What a command's answer holds (`[commands.output]`, ADR-0038 amendment 2): its layout and its sections' titles. */
interface InvocationOutput {
	readonly layout: string;
	readonly sections: readonly { readonly id: string; readonly title: string }[];
}

/** A command run for an agent, as the `command.*` events tell it (glossary: Command invocation). */
export interface Invocation {
	readonly id: string;
	readonly extensionId: string;
	readonly commandId: string;
	readonly threadId: string | null;
	/** The installer's user id: whose agent runs it. */
	readonly userId: string;
	readonly state: InvocationState;
	/** `queued`: none of the agent's runners was connected, so it waits for one. */
	readonly runnerOffline: boolean;
	/** The daemon's own sentence, with `failed`. */
	readonly reason: string;
	/** The checked arguments: Run again sends them as they are. */
	readonly args: Readonly<Record<string, string>>;
	/** The pull requests or issues its arguments name, by argument id order. */
	readonly references: readonly InvocationReference[];
	/** What its answer must hold; null: it answers with a message (and the thread shows a line, not a frame). */
	readonly output: InvocationOutput | null;
	/** The message with its result card (`command.result_posted`); null until its agent posts one. */
	readonly resultMessageId: string | null;
}

/** What is typed into an argument form, and what the hub refused. */
export interface FormDraft {
	/** Argument id → text; an argument that was not touched has no entry (its default shows). */
	readonly values: Readonly<Record<string, string>>;
	/** The hub's refusal of the last run, shown on the form; null before one. */
	readonly refusal: FormRefusal | null;
	/** Run was pressed: from then on what is wrong with a field shows. */
	readonly tried: boolean;
}

export interface FormRefusal {
	readonly code: string;
	readonly title: string;
	/** What the hub said went wrong this time; "" when it said nothing more than the title. */
	readonly detail: string;
	readonly hint: string;
	/** The argument the hub named in the problem's fields (`/args/<id>`, #680); "" when it named none. */
	readonly field: string;
}

export interface FormDraftChange {
	readonly scope: string;
	readonly change: Partial<FormDraft>;
}

/** What `run_command` is asked: a command of an extension, in a thread, with its arguments as text. */
export interface RunCommandRequest {
	readonly extensionId: string;
	readonly commandId: string;
	/** Any message id of the thread it runs in. */
	readonly thread: string;
	readonly args: Readonly<Record<string, string>>;
}

/** A pull request or issue of the thread a `reference` argument offers (#732), as the form lists it. */
export interface ReferenceOptionViewModel {
	/** What picking it sends: its short form (`acme/web-app#812`, `ENG-1234`). */
	readonly value: string;
	readonly title: string | null;
	/** `acme/web-app#12`, `linear:ENG-1234`: marks the tag's state and CI parts. */
	readonly itemKey: string;
	/** Its kind, state and CI as the one reference tag (#729), as the Overview shows it. */
	readonly tag: ReferenceTagViewModel;
	readonly selected: boolean;
}
