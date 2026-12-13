import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useListSelection } from "@/core/actions/use-list-selection";
import { usePlace } from "@/core/actions/use-place";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import {
	useLoadStatusRepository,
	useRequestStatusRepository,
} from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useMyAgentIdRepository,
	useRunnersRepository,
	useSessionsRepository,
	useSessionTailRepository,
	useWakeGrantsRepository,
	useWakeGrantsStaleRepository,
} from "../repositories/use-cockpit.repository";
import {
	actedSummaryViewModel,
	runnersViewModel,
	sessionsViewModel,
	toCockpitRows,
	wakeGrantsViewModel,
} from "../services/agent.mapper";
import { AgentServiceToken } from "../services/agent.service";
import { sessionTailRun } from "../services/session-tail.mapper";

/**
 * Your agent's cockpit (ADR-0006): where it runs (its runners, with presence, harnesses and repos) and what it runs
 * (its thread sessions, with state and holder), and your thread grants (#156: who may wake it in a thread without
 * asking you), which you can revoke. Visible only to you. Listed once, then kept current by events; a new grant is
 * read again.
 */
export function useAgentCockpit() {
	const service = useInjected(AgentServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const agentId = useMyAgentIdRepository();
	const runners = useRunnersRepository();
	const sessions = useSessionsRepository();
	const runnersLoad = useLoadStatusRepository(scope, "runners");
	const sessionsLoad = useLoadStatusRepository(scope, "sessions");
	const tails = useSessionTailRepository();
	const grants = useWakeGrantsRepository();
	const grantsStale = useWakeGrantsStaleRepository();
	const grantsLoad = useLoadStatusRepository(scope, "grants");
	const keepAwakeStatus = useRequestStatusRepository(scope, "keepAwake");
	const loadRunners = () => void scopes.track(scope, "runners", () => service.loadRunners());
	const loadSessions = () => void scopes.track(scope, "sessions", () => service.loadSessions());
	const loadGrants = () => void scopes.track(scope, "grants", () => service.loadGrants());

	useEffect(() => {
		void scopes.track(scope, "runners", () => service.loadRunners());
		void scopes.track(scope, "sessions", () => service.loadSessions());
		void scopes.track(scope, "grants", () => service.loadGrants());
		return () => void scopes.end(scope);
	}, [scopes, scope, service]);

	useEffect(() => {
		if (grantsStale) {
			void scopes.track(scope, "grants", () => service.loadGrants());
		}
	}, [grantsStale, scopes, scope, service]);

	const sessionList = sessionsViewModel(Object.values(sessions ?? {}), Date.now(), tails);
	const grantList = wakeGrantsViewModel(Object.values(grants ?? {}), Date.now());
	// Sessions, then grants, are one list: `j`/`k`, and "revoke" on the selected grant.
	usePlace("agent", agentId ? { agentId } : {});
	const list = useListSelection(scope, toCockpitRows(sessionList, grantList));

	return {
		viewModel: {
			selectedId: list.selectedId,
			agentId,
			agentName: translate("agent.cockpit.yourAgent"),
			keepAwakePending: keepAwakeStatus === "pending",
			runners: {
				status: runners ? ("ready" as const) : runnersLoad,
				list: runnersViewModel(Object.values(runners ?? {})),
			},
			sessions: {
				status: sessions ? ("ready" as const) : sessionsLoad,
				list: sessionList,
				acted: actedSummaryViewModel(Object.values(sessions ?? {})),
			},
			grants: {
				status: grants ? ("ready" as const) : grantsLoad,
				list: grantList,
			},
		},
		handlers: {
			...list.handlers,
			onRetryRunners: loadRunners,
			onRetrySessions: loadSessions,
			onRetryGrants: loadGrants,
			onCopyTail: (sessionId: string, runnerName: string, viewers: readonly string[]) => {
				const run = sessionTailRun(sessionId, runnerName, viewers);
				void actions.runById(run.actionId, contextOf(run.data));
			},
			// The setting shows when `runner.keep_awake_set` arrives; a failure raises the hub's hint as a notice.
			onKeepAwake: (runnerId: string, keepAwake: boolean) =>
				void scopes.track(scope, "keepAwake", () =>
					actions.request(
						"settings.runner.keepAwake",
						contextOf({ runnerId, keepAwake: String(keepAwake) }),
					),
				),
			onRevokeGrant: (grantId: string) =>
				void actions.runById("grant.revoke", contextOf({ grantId })),
		},
	};
}
