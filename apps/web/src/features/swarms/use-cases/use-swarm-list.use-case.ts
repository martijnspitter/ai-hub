import { useEffect, useId } from "react";
import { emptyActionContext } from "@/core/actions/action";
import { useListSelection } from "@/core/actions/use-list-selection";
import { usePlace } from "@/core/actions/use-place";
import { useInjected } from "@/core/di/use-injected";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useSwarmChangesRepository,
	useSwarmListRepository,
} from "../repositories/use-swarms.repository";
import { swarmRowViewModel } from "../services/swarm-list.mapper";
import { SwarmsServiceToken } from "../services/swarms.service";
import type { SwarmListTab } from "../types/swarms.types";

/**
 * Your agent's swarms (`/swarms`): the live ones, then the archived. Read when the page opens and again after any
 * event of a swarm.
 */
export function useSwarmList(tab: SwarmListTab) {
	const service = useInjected(SwarmsServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const list = useSwarmListRepository();
	const changes = useSwarmChangesRepository();
	const load = useLoadStatusRepository(scope, "swarm-list");
	const actions = useInjected(ActionServiceToken);

	// biome-ignore lint/correctness/useExhaustiveDependencies: an event of a swarm (changes) reads the list again
	useEffect(() => {
		void scopes.track(scope, "swarm-list", () => service.loadList());
	}, [scopes, scope, service, changes]);
	useEffect(
		() => () => {
			void scopes.end(scope);
			void scopes.end(`${scope}:tabs`);
		},
		[scopes, scope],
	);
	// The tabs' actions (`1`, `2`) apply while the list is on screen; they have their own scope, the list's is the selection's.
	const tabsScope = `${scope}:tabs`;
	useEffect(() => {
		void actions.publish(tabsScope, ["swarms"], {});
	}, [actions, tabsScope]);

	const live = list?.live.map(swarmRowViewModel) ?? [];
	const archived = list?.archived.map(swarmRowViewModel) ?? [];
	// The rows of the tab on screen are the list (`j`/`k`/`enter`).
	const shown = tab === "archived" ? archived : live;
	usePlace("swarms");
	const selection = useListSelection(
		scope,
		shown.map((row) => ({ id: row.id, openPath: row.href })),
	);

	return {
		viewModel: {
			tab,
			status: list ? ("ready" as const) : load,
			live,
			archived,
			selectedId: selection.selectedId,
		},
		handlers: {
			...selection.handlers,
			onTab: (next: string) =>
				void actions.runById(
					next === "archived" ? "swarms.archived" : "swarms.live",
					emptyActionContext,
				),
			onRetry: () => void scopes.track(scope, "swarm-list", () => service.loadList()),
		},
	};
}
