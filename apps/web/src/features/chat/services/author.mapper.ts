import { translate } from "@/core/i18n/translate";
import type { AuthorKind, AuthorViewModel } from "../types/author.types";
import type { Actor } from "../types/chat.types";

/** How many unit colours the design tokens define (`--color-unit-1` … `--color-unit-8`). */
export const unitCount = 8;

/** A person's unit colour, "1"–"8": the same id always gets the same colour (FNV-1a over the id). */
export function unitOf(personId: string): string {
	let hash = 0x811c9dc5;
	for (let i = 0; i < personId.length; i++) {
		hash ^= personId.charCodeAt(i);
		hash = Math.imul(hash, 0x01000193);
	}
	return String(((hash >>> 0) % unitCount) + 1);
}

/** Up to two initials from a display name: "Anna de Vries" → "AD". */
export function initialsOf(displayName: string): string {
	return displayName
		.split(/\s+/)
		.filter((word) => word !== "")
		.slice(0, 2)
		.map((word) => Array.from(word)[0] ?? "")
		.join("")
		.toUpperCase();
}

function kindOf(actor: Actor, meId: string | null): AuthorKind {
	switch (actor.type) {
		case "user":
			return actor.id === meId ? "me" : "person";
		case "agent":
			return meId !== null && actor.on_behalf_of?.id === meId ? "myAgent" : "agent";
		default:
			return "system";
	}
}

/**
 * Who wrote a message, from the point of view of the person looking (meId): me, my agent, another person, another
 * person's agent (or a service agent, which acts for nobody), or the hub (#160, ADR-0005, ADR-0027).
 */
export function toAuthorViewModel(actor: Actor, meId: string | null): AuthorViewModel {
	return { ...authorOf(actor, meId), agentId: actor.type === "agent" ? actor.id : null };
}

function authorOf(actor: Actor, meId: string | null): Omit<AuthorViewModel, "agentId"> {
	const kind = kindOf(actor, meId);
	const owner = actor.on_behalf_of;
	const handle = translate("actor.handle", { handle: actor.handle });
	switch (kind) {
		case "me":
			return {
				kind,
				name: translate("author.you"),
				handle,
				onBehalfOf: null,
				initials: initialsOf(actor.display_name),
				shape: "round",
				isAgent: false,
				unit: unitOf(actor.id),
				label: translate("author.you"),
			};
		case "myAgent":
			return {
				kind,
				name: translate("author.yourAgent"),
				handle,
				onBehalfOf: null,
				initials: null,
				shape: "hexagon",
				isAgent: true,
				unit: unitOf(owner?.id ?? actor.id),
				label: translate("author.yourAgent"),
			};
		case "person":
			return {
				kind,
				name: actor.display_name,
				handle,
				onBehalfOf: null,
				initials: initialsOf(actor.display_name),
				shape: "round",
				isAgent: false,
				unit: unitOf(actor.id),
				label: actor.display_name,
			};
		case "agent": {
			const onBehalfOf = owner
				? translate("author.onBehalfOf", { owner: owner.display_name })
				: null;
			return {
				kind,
				name: actor.display_name,
				handle,
				onBehalfOf,
				initials: null,
				shape: "hexagon",
				isAgent: true,
				unit: unitOf(owner?.id ?? actor.id),
				label: owner
					? translate("message.onBehalfOf", {
							agent: actor.display_name,
							owner: owner.display_name,
						})
					: actor.display_name,
			};
		}
		case "system":
			return {
				kind,
				name: actor.display_name,
				handle,
				onBehalfOf: null,
				initials: null,
				shape: "square",
				isAgent: false,
				unit: "system",
				label: actor.display_name,
			};
	}
}
