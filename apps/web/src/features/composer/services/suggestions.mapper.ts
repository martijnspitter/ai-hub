import { agentSuggestion, type MentionableAgent } from "@/features/profiles";
import type { Person } from "../types/composer.types";

/** Someone to mention or talk to: a person, or their agent (`@<handle>/agent`). */
export interface Suggestion {
	readonly handle: string;
	readonly label: string;
}

const MAX_SUGGESTIONS = 8;

/** People and agents whose handle or mention name starts with the prefix, then those whose name contains it. */
export function suggest(
	people: readonly Person[],
	prefix: string,
	agents: readonly MentionableAgent[] = [],
): Suggestion[] {
	const query = prefix.toLowerCase();
	const byHandle: Suggestion[] = [];
	const byName: Suggestion[] = [];
	for (const person of people) {
		for (const { names, ...suggestion } of [
			{ handle: person.handle, label: person.displayName, names: [person.displayName] },
			agentSuggestion(person, agents, query),
		]) {
			if (suggestion.handle.startsWith(query)) {
				byHandle.push(suggestion);
			} else if (query !== "" && names.some((name) => name.toLowerCase().includes(query))) {
				byName.push(suggestion);
			}
		}
	}
	return [...byHandle, ...byName].slice(0, MAX_SUGGESTIONS);
}
