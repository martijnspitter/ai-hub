import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useMyAgentIdRepository,
	useRunnersRepository,
	useSessionsRepository,
} from "../repositories/use-cockpit.repository";
import { runnersViewModel, sessionsViewModel } from "../services/agent.mapper";
import { AgentServiceToken } from "../services/agent.service";

/**
 * Your agent's cockpit (ADR-0006): where it runs (its runners, with presence, harnesses and repos) and what it runs
 * (its thread sessions, with state and holder). Visible only to you. Listed once, then kept current by events.
 */
export function useAgentCockpit() {
	const service = useInjected(AgentServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const agentId = useMyAgentIdRepository();
	const runners = useRunnersRepository();
	const sessions = useSessionsRepository();
	const runnersLoad = useLoadStatusRepository(scope, "runners");
	const sessionsLoad = useLoadStatusRepository(scope, "sessions");
	const loadRunners = () => void scopes.track(scope, "runners", () => service.loadRunners());
	const loadSessions = () => void scopes.track(scope, "sessions", () => service.loadSessions());

	useEffect(() => {
		void scopes.track(scope, "runners", () => service.loadRunners());
		void scopes.track(scope, "sessions", () => service.loadSessions());
		return () => void scopes.end(scope);
	}, [scopes, scope, service]);

	return {
		viewModel: {
			agentId,
			agentName: translate("agent.cockpit.yourAgent"),
			runners: {
				status: runners ? ("ready" as const) : runnersLoad,
				list: runnersViewModel(Object.values(runners ?? {})),
			},
			sessions: {
				status: sessions ? ("ready" as const) : sessionsLoad,
				list: sessionsViewModel(Object.values(sessions ?? {}), Date.now()),
			},
		},
		handlers: {
			onRetryRunners: loadRunners,
			onRetrySessions: loadSessions,
		},
	};
}
