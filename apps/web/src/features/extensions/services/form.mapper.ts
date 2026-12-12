import { translate } from "@/core/i18n/translate";
import type { CatalogArg, CatalogCommand, FormDraft, FormRefusal } from "../types/extensions.types";

/** One field of an argument form, built from the declared schema. */
export interface FormFieldViewModel {
	readonly id: string;
	readonly label: string;
	readonly description: string;
	readonly required: boolean;
	/** `text` types it (`integer` with a number keyboard), `choice` picks one of `options`. */
	readonly kind: "text" | "number" | "choice";
	readonly value: string;
	readonly options: readonly { readonly value: string; readonly label: string }[];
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

/** Why a value can't be sent, or "": checked like the hub does, so the person sees it before it is refused. */
function problemWith(arg: CatalogArg, value: string): string {
	if (value.trim() === "") {
		return arg.required ? translate("extensions.form.required", { name: arg.title }) : "";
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

/** A refusal as one line: what the hub said, and what to do. */
export function refusalText(refusal: FormRefusal): string {
	return [refusal.title, refusal.hint].filter((part) => part !== "").join(" ");
}

const argumentCodes = ["missing_argument", "invalid_argument", "unknown_argument"];

/**
 * The argument a refusal is about. The hub names it in the title (`the argument since is not valid: …`,
 * `the command standup needs the argument since`) and carries no field of its own, so it is read from there:
 * the first declared argument the title names. Null when it is about none (or isn't an argument error).
 */
export function refusedArgument(
	command: CatalogCommand,
	refusal: FormRefusal | null,
): string | null {
	if (!refusal || !argumentCodes.includes(refusal.code)) {
		return null;
	}
	const named = /\bargument "?([a-z0-9-]+)"?/.exec(refusal.title)?.[1];
	return command.args.find((arg) => arg.id === named)?.id ?? null;
}

/** The form's fields, with each one's value and what is wrong with it (shown once the person tried to run). */
export function toFormFields(
	command: CatalogCommand,
	draft: FormDraft,
	showProblems: boolean,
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
			kind: options.length > 0 ? "choice" : arg.type === "integer" ? "number" : "text",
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
