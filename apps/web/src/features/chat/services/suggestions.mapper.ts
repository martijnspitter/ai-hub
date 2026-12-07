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
