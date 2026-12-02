import { translate } from "@/core/i18n/translate";
import type { Person } from "../types/chat.types";

/** Someone to mention or talk to: a person, or their agent (`@<handle>/agent`). */
export interface Suggestion {
	readonly handle: string;
	readonly label: string;
}

const MAX_SUGGESTIONS = 8;

/** People and agents whose handle starts with the prefix, then those whose name contains it. */
export function suggest(people: readonly Person[], prefix: string): Suggestion[] {
	const query = prefix.toLowerCase();
	const byHandle: Suggestion[] = [];
	const byName: Suggestion[] = [];
	for (const person of people) {
		const nameMatches = query !== "" && person.displayName.toLowerCase().includes(query);
		for (const suggestion of [
			{ handle: person.handle, label: person.displayName },
			{
				handle: `${person.handle}/agent`,
				label: translate("chat.agentOf", { name: person.displayName }),
			},
		]) {
			if (suggestion.handle.startsWith(query)) {
				byHandle.push(suggestion);
			} else if (nameMatches) {
				byName.push(suggestion);
			}
		}
	}
	return [...byHandle, ...byName].slice(0, MAX_SUGGESTIONS);
}

/** The handle being typed at the caret: the last word before it, with or without its @. */
export function handleQueryAt(text: string, caret: number) {
	const match = /(^|[\s,])@?([a-z0-9._/-]*)$/i.exec(text.slice(0, caret));
	if (!match || match[2] === "") {
		return null;
	}
	const prefix = match[2] ?? "";
	return { start: caret - match[0].length + (match[1] ?? "").length, prefix };
}

/** Handles typed as `@anna bob/agent, carol`. */
export function parseHandles(text: string): string[] {
	return text
		.split(/[\s,]+/)
		.map((word) => word.replace(/^@/, ""))
		.filter((handle) => handle !== "");
}
