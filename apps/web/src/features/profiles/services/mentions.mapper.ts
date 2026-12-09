import { translate } from "@/core/i18n/translate";
import type {
	MentionedAgent,
	ResolveMention,
	ResolveMentionedId,
} from "@/shared/ui/mention-context";
import type { AgentProfile, MentionableAgent } from "../types/profiles.types";

/** The agents of these profiles that act for a person, as a mention names them. */
export function toMentionableAgents(profiles: readonly AgentProfile[]): MentionableAgent[] {
	return profiles.flatMap((profile) =>
		profile.onBehalfOf
			? [
					{
						id: profile.agentId,
						handle: profile.handle,
						mentionName: profile.mentionName,
						name: profile.name,
						named: profile.customName !== "",
						ownerHandle: profile.onBehalfOf.handle,
						ownerName: profile.onBehalfOf.name,
					},
				]
			: [],
	);
}

/** "Alfred · Anna's agent": a named agent with whose it is, or the derived name, which says it already. */
export function agentLabel(agent: Pick<MentionableAgent, "name" | "named" | "ownerName">): string {
	return agent.named
		? translate("profiles.mention.named", { name: agent.name, owner: agent.ownerName })
		: agent.name;
}

/** How a mentioned agent id becomes its handle (what a chip is given); null for an id that is no known agent's. */
export function mentionIdResolver(agents: readonly MentionableAgent[]): ResolveMentionedId {
	const byId = new Map(agents.map((agent) => [agent.id, agent.handle]));
	return (id) => byId.get(id) ?? null;
}

function chipOf(agent: MentionableAgent): MentionedAgent {
	return {
		byline: translate("profiles.mention.byline", { owner: agent.ownerName }),
		title: agentLabel(agent),
	};
}

/**
 * How a chip finds the agent a mention names: by handle, or by mention name. A handle wins, and a mention name two
 * agents share names neither, as the hub resolves them. A mention name that is a known owner's handle names that
 * person, not the agent.
 */
export function mentionResolver(agents: readonly MentionableAgent[]): ResolveMention {
	const byName = new Map<string, MentionableAgent[]>();
	for (const agent of agents) {
		const names = [agent.handle, ...(agent.mentionName ? [agent.mentionName] : [])];
		for (const name of names) {
			byName.set(name, [...(byName.get(name) ?? []), agent]);
		}
	}
	const owners = new Set(agents.map((agent) => agent.ownerHandle));
	return (name) => {
		const key = name.toLowerCase();
		const found = byName.get(key);
		const handleOf = found?.find((agent) => agent.handle === key);
		if (handleOf) {
			return chipOf(handleOf);
		}
		return found?.length === 1 && !owners.has(key) && found[0] ? chipOf(found[0]) : null;
	};
}

/**
 * A person's agent as a suggestion: found by its handle, its mention name or its name, and inserted as its mention name
 * unless the handle is what was typed (`query`, lowercase). An agent not read from the hub is suggested by its handle.
 */
export function agentSuggestion(
	owner: { readonly handle: string; readonly displayName: string },
	agents: readonly MentionableAgent[],
	query: string,
) {
	const agent = agents.find((candidate) => candidate.ownerHandle === owner.handle);
	const handle = `${owner.handle}/agent`;
	if (!agent) {
		return {
			handle,
			label: translate("profiles.agentOf", { name: owner.displayName }),
			names: [owner.displayName],
		};
	}
	return {
		handle: agent.mentionName !== "" && !handle.startsWith(query) ? agent.mentionName : handle,
		label: agentLabel(agent),
		names: [agent.mentionName, agent.name, owner.displayName],
	};
}
