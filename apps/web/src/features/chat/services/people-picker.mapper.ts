import { translate } from "@/core/i18n/translate";
import type { Person } from "../types/chat.types";

/** Someone the "New" picker offers: a person, or their agent. `handle` is what starts the conversation. */
export interface PickerPerson {
	readonly handle: string;
	readonly label: string;
	readonly kind: "person" | "agent";
}

/** The picker is for finding someone, so it lists plenty; the search narrows it. */
export const maxPickerPeople = 50;

/**
 * People and their agents matching the query (handle or name, any case), handle matches first. You are left out (a
 * conversation with yourself is your agent's), your own agent is in. An empty query lists everyone.
 */
export function pickerPeople(
	people: readonly Person[],
	query: string,
	myUserId: string | null,
): PickerPerson[] {
	const needle = query.trim().replace(/^@/, "").toLowerCase();
	const byHandle: PickerPerson[] = [];
	const byName: PickerPerson[] = [];
	for (const person of people) {
		const candidates: PickerPerson[] = [
			...(person.id === myUserId
				? []
				: [{ handle: person.handle, label: person.displayName, kind: "person" as const }]),
			{
				handle: `${person.handle}/agent`,
				label: translate("chat.agentOf", { name: person.displayName }),
				kind: "agent" as const,
			},
		];
		for (const candidate of candidates) {
			if (needle === "" || candidate.handle.toLowerCase().startsWith(needle)) {
				byHandle.push(candidate);
			} else if (
				candidate.handle.toLowerCase().includes(needle) ||
				candidate.label.toLowerCase().includes(needle)
			) {
				byName.push(candidate);
			}
		}
	}
	return [...byHandle, ...byName].slice(0, maxPickerPeople);
}
