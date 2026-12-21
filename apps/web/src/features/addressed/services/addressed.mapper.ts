import { translate } from "@/core/i18n/translate";
import type { AddressedChip, AddressedPerson } from "../types/addressed.types";

const normalized = (handle: string) => handle.trim().replace(/^@/, "").toLowerCase();

/** The agents among the handles a conversation was opened with (`anna/agent`), normalized and without repeats. */
export function agentHandlesOf(handles: readonly string[]): string[] {
	return [...new Set(handles.map(normalized).filter((handle) => handle.includes("/")))];
}

/** The chips for these agents: "For Anna's agent", named after their owner when the people are known. */
export function toAddressedChips(
	handles: readonly string[],
	people: readonly AddressedPerson[],
): AddressedChip[] {
	return handles.map((handle) => {
		const owner = handle.split("/")[0] ?? handle;
		const name = people.find((person) => person.handle === owner)?.displayName ?? owner;
		return {
			handle,
			label: translate("addressed.chip", { name }),
			removeLabel: translate("addressed.remove", { name }),
		};
	});
}
