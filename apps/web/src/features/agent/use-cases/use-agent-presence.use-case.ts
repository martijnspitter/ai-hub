import { useEffect } from "react";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useAgentPresenceRepository } from "../repositories/use-agent-presence.repository";
import { type PresenceViewModel, presenceViewModel } from "../services/agent.mapper";
import { AgentServiceToken } from "../services/agent.service";

export type AgentPresenceViewModel = { readonly ariaLabel: string } & (
	| { readonly status: "loading" }
	| ({ readonly status: "ready" } & PresenceViewModel)
);

/**
 * An agent's presence (working, idle, or offline with its messages queued), read when first shown and again when
 * one of its runners changes (`runner.presence_changed` marks it stale).
 */
export function useAgentPresence(agentId: string, name: string) {
	const service = useInjected(AgentServiceToken);
	const entry = useAgentPresenceRepository(agentId);
	const stale = entry === undefined || entry.stale;

	useEffect(() => {
		if (stale) {
			void service.loadPresence(agentId);
		}
	}, [service, agentId, stale]);

	const ariaLabel = translate("agent.presence.ariaLabel", { name });
	const viewModel: AgentPresenceViewModel = entry
		? { status: "ready", ariaLabel, ...presenceViewModel(entry.presence, entry.since) }
		: { status: "loading", ariaLabel };
	return { viewModel, handlers: {} };
}
