import { useCallback } from "react";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useLoad } from "@/core/use-cases/use-load";
import {
	useMyAgentIdRepository,
	useRunnersRepository,
	useSessionsRepository,
} from "../repositories/use-cockpit.repository";
import { AgentServiceToken } from "../services/agent.service";
import { runnersViewModel, sessionsViewModel } from "./agent.view-model";

/**
 * Your agent's cockpit (ADR-0006): where it runs (its runners, with presence, harnesses and repos) and what it runs
 * (its thread sessions, with state and holder). Visible only to you. Listed once, then kept current by events.
 */
export function useAgentCockpit() {
	const service = useInjected(AgentServiceToken);
	const agentId = useMyAgentIdRepository();
	const runners = useRunnersRepository();
	const sessions = useSessionsRepository();
	const runners$ = useLoad(useCallback(() => service.loadRunners(), [service]));
	const sessions$ = useLoad(useCallback(() => service.loadSessions(), [service]));

	return {
		viewModel: {
			agentId,
			agentName: translate("agent.cockpit.yourAgent"),
			runners: {
				status: runners ? ("ready" as const) : runners$.status,
				list: runnersViewModel(Object.values(runners ?? {})),
			},
			sessions: {
				status: sessions ? ("ready" as const) : sessions$.status,
				list: sessionsViewModel(Object.values(sessions ?? {}), Date.now()),
			},
		},
		handlers: {
			onRetryRunners: runners$.retry,
			onRetrySessions: sessions$.retry,
		},
	};
}
