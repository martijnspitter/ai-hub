import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useSessionsRepository } from "../repositories/use-cockpit.repository";
import { threadSessionViewModel } from "../services/agent.mapper";
import { AgentServiceToken } from "../services/agent.service";

/** Your agent's session in a thread, for the thread's side panel; the sessions are read once if nobody has yet. */
export function useThreadSession(threadId: string) {
	const service = useInjected(AgentServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const sessions = useSessionsRepository();

	useEffect(() => {
		if (sessions === null) {
			void scopes.track(scope, "sessions", () => service.loadSessions());
		}
	}, [scopes, scope, service, sessions]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	return {
		viewModel: {
			session: sessions
				? threadSessionViewModel(Object.values(sessions), threadId, Date.now())
				: null,
		},
	};
}
