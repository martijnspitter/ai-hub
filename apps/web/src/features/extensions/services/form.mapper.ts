import type { CommandFailure } from "@/core/commands/command";
import { isTranslationKey, translate } from "@/core/i18n/translate";
import { type OverviewReference, referenceRow } from "@/features/references";
import type {
	CatalogArg,
	CatalogCommand,
	FormDraft,
	FormRefusal,
	ReferenceOptionViewModel,
} from "../types/extensions.types";

/** One field of an argument form, built from the declared schema. */
export interface FormFieldViewModel {
	readonly id: string;
	readonly label: string;
	readonly description: string;
	readonly required: boolean;
	/**
	 * `text` types it (`integer` with a number keyboard), `choice` picks one of `options`, `reference` picks one of the
	 * thread's pull requests and issues (`references`) or types one (#732).
	 */
	readonly kind: "text" | "number" | "choice" | "reference";
	readonly value: string;
	readonly options: readonly { readonly value: string; readonly label: string }[];
	/** A `reference`: the thread's pull requests and issues it takes; empty for other kinds. */
	readonly references: readonly ReferenceOptionViewModel[];
	/** A `reference`: what shows instead of the list (still reading, or none it takes); "" when the list shows. */
	readonly referencesNote: string;
	/** What is wrong with the value, from the form or from the hub's refusal; "" when nothing is. */
	readonly error: string;
}

const booleanOptions = ["true", "false"] as const;

/** What a field offers: a boolean is a choice of `true` and `false`. */
function optionsOf(arg: CatalogArg): readonly string[] {
	return arg.type === "boolean" ? booleanOptions : arg.options;
}

/** The value a field shows: what was typed, else the declared default. */
function fieldValue(arg: CatalogArg, draft: FormDraft): string {
	return draft.values[arg.id] ?? arg.default;
}

/**
 * The forms a reference is typed in, as the hub reads them (shared/references in Go): a GitHub pull request or issue URL,
 * `owner/repo#12`, `#12` or `12`, a Linear issue's key or URL. Which item it is, and whether the thread has it, the hub says.
 */
const typedReference =
	/^(?:https?:\/\/(?:www\.)?github\.com\/[A-Za-z0-9-]+\/[A-Za-z0-9._-]+\/(?:pull|issues)\/[1-9]\d*(?:[#?/]\S*)?|[A-Za-z0-9-]+\/[A-Za-z0-9._-]+#[1-9]\d*|#?[1-9]\d*|[A-Za-z][A-Za-z0-9]{1,9}-[1-9]\d*|https?:\/\/(?:www\.)?linear\.app\/\S+)$/;

/** Why a value can't be sent, or "": checked like the hub does, so the person sees it before it is refused. */
function problemWith(arg: CatalogArg, value: string): string {
	if (value.trim() === "") {
		return arg.required ? translate("extensions.form.required", { name: arg.title }) : "";
	}
	if (arg.type === "reference" && !typedReference.test(value.trim())) {
		return translate("extensions.form.reference", { name: arg.title });
	}
	if (arg.type === "integer" && !/^-?\d+$/.test(value.trim())) {
		return translate("extensions.form.integer", { name: arg.title });
	}
	const options = optionsOf(arg);
	if ((arg.type === "choice" || arg.type === "boolean") && !options.includes(value)) {
		return translate("extensions.form.choice", { name: arg.title });
	}
	return "";
}

/** A refusal as one line: what the hub said (in our words when we know its code), and what to do. */
export function refusalText(refusal: FormRefusal): string {
	const key = `problem.${refusal.code}`;
	const said = isTranslationKey(key) ? translate(key) : refusal.detail || refusal.title;
	return [said, refusal.hint].filter((part) => part !== "").join(" ");
}

const argumentPointer = "/args/";

/** The argument id a field of a problem points at (`/args/<id>`, a JSON pointer), or "" for any other field. */
function argumentOf(field: string): string {
	if (!field.startsWith(argumentPointer)) {
		return "";
	}
	const id = field.slice(argumentPointer.length);
	return id.includes("/") ? "" : id.replaceAll("~1", "/").replaceAll("~0", "~");
}

/** The hub's refusal of a run, as the form keeps it: the argument it is about comes from the fields the problem names. */
export function refusalOf(failure: CommandFailure): FormRefusal {
	const field = (failure.fields ?? []).map((f) => argumentOf(f.field)).find((id) => id !== "");
	return {
		code: failure.code,
		title: failure.title,
		detail: failure.detail ?? "",
		hint: failure.hint ?? "",
		field: field ?? "",
	};
}

/** The declared argument a refusal is about, or null when it names none (or one the form doesn't have). */
export function refusedArgument(
	command: CatalogCommand,
	refusal: FormRefusal | null,
): string | null {
	if (!refusal || refusal.field === "") {
		return null;
	}
	return command.args.find((arg) => arg.id === refusal.field)?.id ?? null;
}

/** The thread's pull requests and issues as the form has them: read from its Overview, or still being read. */
export interface ThreadReferences {
	readonly items: readonly OverviewReference[];
	/** The Overview hasn't answered yet. */
	readonly loading: boolean;
}

/** Whether a reference argument takes an item: a Linear issue is an issue, a mention (`either`) may be both. */
function takes(arg: CatalogArg, item: OverviewReference): boolean {
	const kind = item.provider === "linear" ? "issue" : item.kind;
	return arg.kinds.length === 0 || kind === "either" || arg.kinds.includes(kind);
}

/** "The thread references no pull request yet": what a reference argument takes, in words. */
function noneNote(arg: CatalogArg): string {
	const pr = arg.kinds.includes("pull_request");
	const issue = arg.kinds.includes("issue");
	if (pr && !issue) {
		return translate("extensions.form.references.nonePullRequest");
	}
	if (issue && !pr) {
		return translate("extensions.form.references.noneIssue");
	}
	return translate("extensions.form.references.none");
}

/** The thread's pull requests and issues a reference argument offers, and the one picked (by its short form). */
function referenceOptions(
	arg: CatalogArg,
	value: string,
	refs: ThreadReferences,
): { references: ReferenceOptionViewModel[]; referencesNote: string } {
	if (arg.type !== "reference") {
		return { references: [], referencesNote: "" };
	}
	const picked = value.trim().toLowerCase();
	const references = refs.items
		.filter((item) => takes(arg, item))
		.map((item) => {
			const row = referenceRow(item);
			return {
				value: item.label,
				label: row.label,
				title: row.title,
				itemKey: row.itemKey,
				tag: row.tag,
				selected: picked !== "" && picked === item.label.toLowerCase(),
			};
		});
	if (references.length > 0) {
		return { references, referencesNote: "" };
	}
	return {
		references,
		referencesNote: refs.loading ? translate("extensions.form.references.loading") : noneNote(arg),
	};
}

/** How a field is filled in: picked from a list, a choice, a number or text. */
function fieldKind(arg: CatalogArg, options: readonly string[]): FormFieldViewModel["kind"] {
	if (arg.type === "reference") {
		return "reference";
	}
	if (options.length > 0) {
		return "choice";
	}
	return arg.type === "integer" ? "number" : "text";
}

const noReferences: ThreadReferences = { items: [], loading: false };

/** The form's fields, with each one's value and what is wrong with it (shown once the person tried to run). */
export function toFormFields(
	command: CatalogCommand,
	draft: FormDraft,
	showProblems: boolean,
	refs: ThreadReferences = noReferences,
): FormFieldViewModel[] {
	const refused = refusedArgument(command, draft.refusal);
	return command.args.map((arg) => {
		const value = fieldValue(arg, draft);
		const options = optionsOf(arg);
		const own = showProblems ? problemWith(arg, value) : "";
		return {
			id: arg.id,
			label: arg.title,
			description: arg.description,
			required: arg.required,
			kind: fieldKind(arg, options),
			...referenceOptions(arg, value, refs),
			value,
			options: [
				...(arg.required || arg.default !== "" || options.length === 0
					? []
					: [{ value: "", label: translate("extensions.form.none") }]),
				...options.map((option) => ({ value: option, label: option })),
			],
			error: own || (refused === arg.id && draft.refusal ? refusalText(draft.refusal) : ""),
		};
	});
}

/** Whether the command takes a pull request or an issue of the thread: the form reads the thread's then. */
export function hasReferenceArgument(command: CatalogCommand | undefined): boolean {
	return command?.args.some((arg) => arg.type === "reference") ?? false;
}

/** Picking a reference runs the command at once when it is the command's only argument (#732): one click. */
export function picksAndRuns(command: CatalogCommand): boolean {
	return command.args.length === 1;
}

/** The draft with a value picked (a reference from the list): the hub's last refusal no longer applies. */
export function withValue(draft: FormDraft, id: string, value: string): FormDraft {
	return { ...draft, values: { ...draft.values, [id]: value }, refusal: null };
}

/** Whether the values as they stand can be sent. */
export function isRunnable(command: CatalogCommand, draft: FormDraft): boolean {
	return command.args.every((arg) => problemWith(arg, fieldValue(arg, draft)) === "");
}

/** The arguments to send: every one that has a value (the typed text or the default), as text. */
export function argsToSend(command: CatalogCommand, draft: FormDraft): Record<string, string> {
	const out: Record<string, string> = {};
	for (const arg of command.args) {
		const value = fieldValue(arg, draft).trim();
		if (value !== "") {
			out[arg.id] = value;
		}
	}
	return out;
}

/** A refusal that sits on no field: the form shows it above the buttons, with its hint. */
export function generalRefusal(command: CatalogCommand, draft: FormDraft): FormRefusal | null {
	return draft.refusal && refusedArgument(command, draft.refusal) === null ? draft.refusal : null;
}

/**
 * The prompt a command's drill-down shows under "Show prompt" (#738): a hub command's, as the hub holds it, so the person
 * reads what their agent will follow before running it. "" for a linked command (its prompt stays on its machine).
 */
export function hubPromptOf(command: CatalogCommand | undefined): string {
	return command?.source === "hub" ? command.prompt : "";
}
