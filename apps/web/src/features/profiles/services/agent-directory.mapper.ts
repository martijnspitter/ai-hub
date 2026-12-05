import { translate } from "@/core/i18n/translate";
import { panelValue, parsePanel, withPanel } from "@/shared/lib/panel";
import { paths } from "@/shared/lib/paths";
import type { AgentFilter, AgentProfile } from "../types/profiles.types";

/** One agent of the directory: its profile link, and the link that shows its summary in the side panel. */
export function toAgentRow(agent: AgentProfile, filter: AgentFilter) {
	return {
		id: agent.agentId,
		href: paths.agentProfile(agent.agentId),
		previewHref: withPanel(paths.agentsFor(filter), panelValue.agent(agent.agentId)),
		name: agent.name,
		handle: translate("profiles.handle", { handle: agent.handle }),
		onBehalfOf: agent.onBehalfOf ? translate("profiles.onBehalfOf", agent.onBehalfOf) : null,
		expertise: [...agent.tags, ...agent.repos].join(" · "),
	};
}

/** The agent `?panel=` names, if it is among the `agents` shown; anything else is ignored. */
export function panelAgent(panel: string, agents: readonly AgentProfile[]): AgentProfile | null {
	const parsed = parsePanel(panel);
	return parsed?.kind === "agent"
		? (agents.find((agent) => agent.agentId === parsed.agentId) ?? null)
		: null;
}

/** An agent's summary in the side panel. `closeHref` is the directory without a panel. */
export function toAgentPanel(agent: AgentProfile, closeHref: string) {
	return {
		name: agent.name,
		handle: translate("profiles.handle", { handle: agent.handle }),
		onBehalfOf: agent.onBehalfOf ? translate("profiles.onBehalfOf", agent.onBehalfOf) : null,
		description: agent.description,
		expertise: agent.expertise,
		tags: agent.tags,
		repos: agent.repos,
		profileHref: paths.agentProfile(agent.agentId),
		closeHref,
	};
}
