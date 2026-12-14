import type { CatalogCommand } from "../types/extensions.types";

/** Someone to run: a command offered while `/` is typed at the start of the composer. */
export interface SlashSuggestion {
	/** What follows the slash: `gate`, or `acme/gate` where another command takes the bare id. */
	readonly handle: string;
	readonly label: string;
}

const MAX_SUGGESTIONS = 8;

/**
 * The id a command is typed with: its own, unless another command competes for it (then `<extension>/<id>`). Your own
 * linked command wins the bare id over the hub's (ADR-0038 amendment 1): `/gate` is yours, the hub's stays `/hub/gate`.
 * Two of your own sharing an id both go in full. The CLI's `hub command run` resolves a bare id the same way.
 */
export function slashIdOf(command: CatalogCommand, all: readonly CatalogCommand[]): string {
	const competes = all.some(
		(other) =>
			other !== command &&
			other.id === command.id &&
			(command.source === "hub" || other.source === "linked"),
	);
	return competes ? `${command.extensionId}/${command.id}` : command.id;
}

/** Commands whose id starts with the prefix, then those whose id or title contains it. */
export function suggestCommands(
	commands: readonly CatalogCommand[],
	prefix: string,
): SlashSuggestion[] {
	const query = prefix.toLowerCase();
	const byId: SlashSuggestion[] = [];
	const byName: SlashSuggestion[] = [];
	for (const command of commands) {
		const suggestion = { handle: slashIdOf(command, commands), label: command.title };
		if (suggestion.handle.toLowerCase().startsWith(query)) {
			byId.push(suggestion);
		} else if (
			query !== "" &&
			(suggestion.handle.toLowerCase().includes(query) ||
				command.title.toLowerCase().includes(query))
		) {
			byName.push(suggestion);
		}
	}
	return [...byId, ...byName].slice(0, MAX_SUGGESTIONS);
}

/** What `/gate 430 since=monday` asks for. */
export interface SlashRun {
	readonly command: CatalogCommand;
	readonly args: Readonly<Record<string, string>>;
}

/** Words of a line, a double-quoted run (`since="last friday"`) staying one word. */
function wordsOf(line: string): string[] {
	return (line.match(/(?:[^\s"]+|"[^"]*")+/g) ?? []).map((word) => word.replace(/"/g, ""));
}

const named = /^([a-z0-9-]+)=(.*)$/;

/**
 * A composer line that runs a command: `/<id>`, then the first argument as plain words and the others as `key=value`
 * (`/gate 430`, `/standup since=monday`). Null when the text is not a command of the catalog: an unknown `/xyz` is a
 * message like any other, and so is an id that two of your extensions share and was typed bare.
 */
export function parseSlash(text: string, commands: readonly CatalogCommand[]): SlashRun | null {
	const line = text.trim();
	if (!line.startsWith("/")) {
		return null;
	}
	const space = line.search(/\s/);
	const typed = (space === -1 ? line : line.slice(0, space)).slice(1).toLowerCase();
	const matches = commands.filter(
		(command) => slashIdOf(command, commands).toLowerCase() === typed,
	);
	const command = matches.length === 1 ? matches[0] : undefined;
	if (!command) {
		return null;
	}
	const args: Record<string, string> = {};
	const positional: string[] = [];
	for (const word of wordsOf(space === -1 ? "" : line.slice(space))) {
		const pair = named.exec(word);
		if (pair) {
			args[pair[1] ?? ""] = pair[2] ?? "";
		} else {
			positional.push(word);
		}
	}
	if (positional.length > 0) {
		// With no argument declared the hub refuses it by name, which says what the command takes.
		args[command.args[0]?.id ?? "arg"] ??= positional.join(" ");
	}
	return { command, args };
}

/**
 * A line that names a command and nothing else, while it needs a pull request or an issue (#732): `/review` opens the
 * command's form, which offers the thread's, instead of running and being refused.
 */
export function needsReferencePick(run: SlashRun): boolean {
	return (
		Object.keys(run.args).length === 0 &&
		run.command.args.some((arg) => arg.type === "reference" && arg.required)
	);
}
