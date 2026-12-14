import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useListSelection } from "@/core/actions/use-list-selection";
import { usePlace } from "@/core/actions/use-place";
import { useInjected } from "@/core/di/use-injected";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { AgentServiceToken, sessionTailRun, useSessionTailRepository } from "@/features/agent";
import {
	useWorkChangesRepository,
	useWorkStatusRepository,
} from "../repositories/use-work.repository";
import {
	splitWorkSections,
	toWorkSelectables,
	workSectionsViewModel,
	workSwarmsViewModel,
} from "../services/work.mapper";
import { WorkServiceToken } from "../services/work.service";

/**
 * Work in progress at a glance (#176): your agent's sessions, its swarms, what you wait on,
 * who waits on you, and what finished.
 * The hub derives it; it is read when the home page opens and again after every event that changes it.
 */
export function useWorkStatus() {
	const service = useInjected(WorkServiceToken);
	const agent = useInjected(AgentServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const status = useWorkStatusRepository();
	const changes = useWorkChangesRepository();
	const load = useLoadStatusRepository(scope, "work");
	const tails = useSessionTailRepository();

	// biome-ignore lint/correctness/useExhaustiveDependencies: an event that changes the work (changes) reads it again
	useEffect(() => {
		void scopes.track(scope, "work", () => service.loadStatus());
	}, [scopes, scope, service, changes]);

	// Which runner a session runs on is what "Copy terminal command" says (#413); read quietly, once per visit.
	useEffect(() => {
		void agent.loadSessionTailTargetsQuietly();
	}, [agent]);

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	const swarms = status ? workSwarmsViewModel(status, Date.now()) : [];
	const sections = status ? workSectionsViewModel(status, Date.now(), tails) : [];
	// The page's rows are one list: `j`/`k`/`enter`, and "stop sub-agent" or "stop session" on the selected row.
	usePlace("work");
	const list = useListSelection(scope, toWorkSelectables(swarms, sections));
	// "Waiting on you" above the swarms and the other sections, so what you answer doesn't move (#730).
	const { first, rest } = splitWorkSections(sections);

	return {
		viewModel: {
			status: status ? ("ready" as const) : load,
			firstSections: first,
			sections: rest,
			swarms,
			selectedId: list.selectedId,
		},
		handlers: {
			...list.handlers,
			onRetry: () => void scopes.track(scope, "work", () => service.loadStatus()),
			onStop: (sessionId: string) => void actions.runById("session.stop", contextOf({ sessionId })),
			onCopyTail: (sessionId: string, runnerName: string, viewers: readonly string[]) => {
				const run = sessionTailRun(sessionId, runnerName, viewers);
				void actions.runById(run.actionId, contextOf(run.data));
			},
			onStopSubAgent: (swarmId: string, number: number) =>
				void actions.runById("subAgent.stop", contextOf({ swarmId, number: String(number) })),
		},
	};
}
