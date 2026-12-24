import type { CommandFailure } from "@/core/commands/command";
import { translate } from "@/core/i18n/translate";
import {
	argsToSend,
	type CatalogCommand,
	type FormFieldViewModel,
	type FormRefusal,
	isRunnable,
	parseSlash,
	refusalOf,
	refusalText,
	slashIdOf,
	toFormFields,
} from "@/features/extensions";
import { maxMessageLength, messageExcess } from "@/shared/lib/message-length";
import { shortRepo } from "@/shared/lib/repos";
import type {
	CommandFormViewModel,
	NewThreadDraft,
	NewThreadFormViewModel,
} from "../types/new-thread.types";

/** A thread's title is the first line of its root, up to this many characters (`toThreadTitle`). */
const maxTitle = 120;
/** The place of a refusal that names none of the declared arguments. */
const onTitle = "@title";
const onMessage = "@message";
const onRepo = "@repo";

/** The id the command select holds. */
function commandIdOf(command: Pick<CatalogCommand, "extensionId" | "id">): string {
	return `${command.extensionId}/${command.id}`;
}

/** The command a draft is set to; the first of the catalog while it names none (or one that is gone). */
export function commandOfDraft(
	commands: readonly CatalogCommand[],
	draft: Pick<NewThreadDraft, "extensionId" | "commandId">,
): CatalogCommand | null {
	return (
		commands.find((c) => c.extensionId === draft.extensionId && c.id === draft.commandId) ??
		commands[0] ??
		null
	);
}

/**
 * The body of the first message: the title is its first line (the thread's title), then the message, then, for "Ask my
 * agent", a mention of your agent on a line of its own so it takes the thread at once.
 */
export function messageBody(input: {
	readonly title: string;
	readonly message: string;
	readonly askAgent: boolean;
	readonly agentHandle: string;
}): string {
	const paragraphs = [
		input.title.trim(),
		input.message.trim(),
		input.askAgent ? `@${input.agentHandle}` : "",
	];
	return paragraphs.filter((paragraph) => paragraph !== "").join("\n\n");
}

/** The repo a new thread is posted with: the one chosen, when it is not the channel's own (the thread follows that anyway). */
export function repoToSend(chosen: string, channelRepo: string): string | undefined {
	return chosen !== "" && chosen !== channelRepo ? chosen : undefined;
}

const quoted = (value: string) => (/\s/.test(value) ? `"${value}"` : value);

/**
 * The command line the thread's root carries, as it is typed in a thread (`/review acme/web-app#812 focus=tests`): the
 * first argument as plain words, the others as `key=value`; arguments left at their default stay out.
 */
export function commandLine(
	command: CatalogCommand,
	all: readonly CatalogCommand[],
	args: Readonly<Record<string, string>>,
): string {
	const words = [`/${slashIdOf(command, all)}`];
	command.args.forEach((arg, index) => {
		const value = args[arg.id];
		if (value === undefined || (arg.default !== "" && value === arg.default)) {
			return;
		}
		words.push(index === 0 ? quoted(value) : `${arg.id}=${quoted(value)}`);
	});
	return words.join(" ");
}

/** A title that is a command line (`/standup since=monday`) of the catalog: what it asks for, else null. */
export function titleAsCommand(
	title: string,
	commands: readonly CatalogCommand[],
): { command: CatalogCommand; values: Readonly<Record<string, string>> } | null {
	const run = parseSlash(title, commands);
	return run ? { command: run.command, values: run.args } : null;
}

/** What `post_message` or `run_command` is asked to start the thread with. */
export type NewThreadRequest =
	| { readonly kind: "message"; readonly body: string; readonly repo: string | undefined }
	| {
			readonly kind: "command";
			readonly extensionId: string;
			readonly commandId: string;
			readonly args: Readonly<Record<string, string>>;
			/** "" leaves the hub's default: the command line. */
			readonly title: string;
			readonly repo: string | undefined;
	  };

/** Why the form can't start yet, by field; every one "" when it can. Shown once the person tried. */
export interface NewThreadProblems {
	readonly title: string;
	readonly message: string;
	readonly command: boolean;
}

export function problemsOf(
	draft: NewThreadDraft,
	command: CatalogCommand | null,
	agentHandle: string,
): NewThreadProblems {
	if (draft.mode === "command") {
		return {
			title: "",
			message: "",
			command: command === null || !isRunnable(command, formOf(draft)),
		};
	}
	const body = messageBody({ ...draft, agentHandle });
	return {
		title: draft.title.trim() === "" ? translate("newThread.field.title.error") : "",
		message: messageExcess(body) > 0 ? translate("newThread.field.message.tooLong") : "",
		command: false,
	};
}

/** The request a draft makes, or null while the form is not ready (`problemsOf` says what is missing). */
export function toRequest(
	draft: NewThreadDraft,
	command: CatalogCommand | null,
	input: { readonly channelRepo: string; readonly agentHandle: string },
): NewThreadRequest | null {
	if (draft.mode === "command") {
		if (command === null || !isRunnable(command, formOf(draft))) {
			return null;
		}
		return {
			kind: "command",
			extensionId: command.extensionId,
			commandId: command.id,
			args: argsToSend(command, formOf(draft)),
			title: draft.title.trim(),
			repo: repoToSend(draft.repo, input.channelRepo),
		};
	}
	const problems = problemsOf(draft, command, input.agentHandle);
	if (problems.title !== "" || problems.message !== "") {
		return null;
	}
	return {
		kind: "message",
		body: messageBody({ ...draft, agentHandle: input.agentHandle }),
		repo: repoToSend(draft.repo, input.channelRepo),
	};
}

/** The draft's arguments as the argument form keeps them. */
function formOf(draft: NewThreadDraft) {
	return { values: draft.values, refusal: draft.refusal, tried: draft.tried };
}

/**
 * The hub's refusal as the form keeps it: the argument it is about (`/args/<id>`) or, for a message, the field its
 * pointer names (`/body` is the message, `/repo` the repo, `/title` the title).
 */
export function refusalOfFailure(failure: CommandFailure): FormRefusal {
	const refusal = refusalOf(failure);
	if (refusal.field !== "") {
		return refusal;
	}
	const pointer = failure.fields?.[0]?.field ?? "";
	const field =
		pointer === "/body"
			? onMessage
			: pointer === "/repo"
				? onRepo
				: pointer === "/title"
					? onTitle
					: "";
	return { ...refusal, field };
}

/** What a refusal says about one of the form's own fields, "" for any other. */
function refusedOn(refusal: FormRefusal | null, field: string): string {
	return refusal?.field === field ? refusalText(refusal) : "";
}

/** Whether a refusal sits on no field of the form: the form shows it above the buttons, with its hint. */
function isGeneral(refusal: FormRefusal | null, command: CatalogCommand | null): boolean {
	if (refusal === null) {
		return false;
	}
	return (
		refusal.field === "" ||
		(!refusal.field.startsWith("@") && !command?.args.some((arg) => arg.id === refusal.field))
	);
}

/** A reference argument has nothing to pick from in a thread that doesn't exist yet: the field takes a typed one. */
function withoutThread(field: FormFieldViewModel): FormFieldViewModel {
	return field.kind === "reference"
		? { ...field, references: [], referencesNote: translate("newThread.command.reference.note") }
		: field;
}

function commandForm(
	command: CatalogCommand | null,
	commands: readonly CatalogCommand[],
	draft: NewThreadDraft,
): CommandFormViewModel {
	const options = commands.map((c) => ({
		value: commandIdOf(c),
		label: `/${slashIdOf(c, commands)}`,
	}));
	if (command === null) {
		return { id: "", commands: options, fields: [], line: "" };
	}
	const form = formOf(draft);
	return {
		id: commandIdOf(command),
		commands: options,
		fields: toFormFields(command, form, draft.tried).map(withoutThread),
		line: commandLine(command, commands, argsToSend(command, form)),
	};
}

/** What the live form draws, from the draft, the catalog and what the channel and you are. */
export function toFormViewModel(input: {
	readonly draft: NewThreadDraft;
	readonly commands: readonly CatalogCommand[];
	readonly channelRepo: string;
	readonly agentName: string;
	readonly agentHandle: string;
	readonly sending: boolean;
}): NewThreadFormViewModel {
	const { draft, commands } = input;
	const command = commandOfDraft(commands, draft);
	const problems = draft.tried
		? problemsOf(draft, command, input.agentHandle)
		: { title: "", message: "", command: false };
	const commandMode = draft.mode === "command";
	const general = isGeneral(draft.refusal, commandMode ? command : null) ? draft.refusal : null;
	return {
		mode: draft.mode,
		title: draft.title,
		titlePlaceholder:
			commandMode && command !== null
				? commandLine(command, commands, argsToSend(command, formOf(draft)))
				: "",
		titleError: problems.title || refusedOn(draft.refusal, onTitle),
		titleFocused: false,
		titleMax: maxTitle,
		message: draft.message,
		messageMax: maxMessageLength,
		messageError: problems.message || refusedOn(draft.refusal, onMessage),
		repo: shortRepo(draft.repo === "" ? input.channelRepo : draft.repo),
		channelRepo: shortRepo(input.channelRepo),
		repoError: refusedOn(draft.refusal, onRepo),
		askAgent: draft.askAgent,
		agentName: input.agentName,
		command: commandMode ? commandForm(command, commands, draft) : null,
		refusal: general ? refusalText(general) : "",
		sending: input.sending,
	};
}
