import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useWorkChangesRepository,
	useWorkStatusRepository,
} from "../repositories/use-work.repository";
import {
	workSectionsViewModel,
	workSwarmsViewModel,
	workTasksViewModel,
} from "../services/work.mapper";
import { WorkServiceToken } from "../services/work.service";

/**
 * Work in progress at a glance (#176): your agent's sessions, its swarms and the tasks it holds (#191), what you wait on,
 * who waits on you, and what finished.
 * The hub derives it; it is read when the home page opens and again after every event that changes it.
 */
export function useWorkStatus() {
	const service = useInjected(WorkServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const status = useWorkStatusRepository();
	const changes = useWorkChangesRepository();
	const load = useLoadStatusRepository(scope, "work");

	// biome-ignore lint/correctness/useExhaustiveDependencies: an event that changes the work (changes) reads it again
	useEffect(() => {
		void scopes.track(scope, "work", () => service.loadStatus());
	}, [scopes, scope, service, changes]);

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	return {
		viewModel: {
			status: status ? ("ready" as const) : load,
			sections: status ? workSectionsViewModel(status, Date.now()) : [],
			swarms: status ? workSwarmsViewModel(status, Date.now()) : [],
			tasks: status ? workTasksViewModel(status.tasks, Date.now()) : [],
		},
		handlers: {
			// The sub-agent whose row has focus is the selected one: "stop sub-agent" applies to it.
			onSelectSubAgent: (selected: { swarmId: string; number: number } | null) =>
				void actions.publish(
					scope,
					selected ? ["sub-agent"] : [],
					selected ? { swarmId: selected.swarmId, number: String(selected.number) } : {},
				),
			onRetry: () => void scopes.track(scope, "work", () => service.loadStatus()),
			onStop: (sessionId: string) => void actions.runById("session.stop", contextOf({ sessionId })),
			onStopSubAgent: (swarmId: string, number: number) =>
				void actions.runById("subAgent.stop", contextOf({ swarmId, number: String(number) })),
		},
	};
}
