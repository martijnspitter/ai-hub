import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useSwarmChangesRepository,
	useSwarmListRepository,
} from "../repositories/use-swarms.repository";
import { swarmRowViewModel } from "../services/swarm-list.mapper";
import { SwarmsServiceToken } from "../services/swarms.service";

/**
 * Your agent's swarms (`/swarms`): the live ones, then the archived. Read when the page opens and again after any
 * event of a swarm.
 */
export function useSwarmList() {
	const service = useInjected(SwarmsServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const list = useSwarmListRepository();
	const changes = useSwarmChangesRepository();
	const load = useLoadStatusRepository(scope, "swarm-list");

	// biome-ignore lint/correctness/useExhaustiveDependencies: an event of a swarm (changes) reads the list again
	useEffect(() => {
		void scopes.track(scope, "swarm-list", () => service.loadList());
	}, [scopes, scope, service, changes]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	return {
		viewModel: {
			status: list ? ("ready" as const) : load,
			live: list?.live.map(swarmRowViewModel) ?? [],
			archived: list?.archived.map(swarmRowViewModel) ?? [],
		},
		handlers: {
			onRetry: () => void scopes.track(scope, "swarm-list", () => service.loadList()),
		},
	};
}
