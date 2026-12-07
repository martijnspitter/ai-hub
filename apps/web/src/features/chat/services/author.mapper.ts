import { translate } from "@/core/i18n/translate";
import { derivedAgentName } from "@/shared/lib/actor-names";
import { initialsOf, unitOf } from "@/shared/lib/author-mark";
import type { AuthorKind, AuthorViewModel, AuthorVoice } from "../types/author.types";
import type { Actor } from "../types/chat.types";

export { initialsOf, unitCount, unitOf } from "@/shared/lib/author-mark";

function voiceOf(kind: AuthorKind): AuthorVoice {
	switch (kind) {
		case "me":
		case "person":
			return "person";
		case "myAgent":
		case "agent":
			return "agent";
		case "system":
			return "hub";
	}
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
	const author = authorOf(actor, meId);
	return {
		...author,
		voice: voiceOf(author.kind),
		agentId: actor.type === "agent" ? actor.id : null,
	};
}

function authorOf(actor: Actor, meId: string | null): Omit<AuthorViewModel, "agentId" | "voice"> {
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
		case "myAgent": {
			// Named by you (#402): the name shows with who it acts for, never alone; derived, it is "Your agent".
			const named =
				owner !== undefined && actor.display_name !== derivedAgentName(owner.display_name);
			const label = named
				? translate("author.namedYourAgent", { agent: actor.display_name })
				: translate("author.yourAgent");
			return {
				kind,
				name: named ? actor.display_name : translate("author.yourAgent"),
				handle,
				onBehalfOf: named ? translate("author.onBehalfOfYou") : null,
				initials: null,
				shape: "hexagon",
				isAgent: true,
				unit: unitOf(owner?.id ?? actor.id),
				label,
			};
		}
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
