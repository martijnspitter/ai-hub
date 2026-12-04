import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useSwarmChangesRepository,
	useSwarmChannelRepository,
} from "../repositories/use-swarms.repository";
import { swarmSubAgentsViewModel } from "../services/swarms.mapper";
import { SwarmsServiceToken } from "../services/swarms.service";

/**
 * Watching a swarm channel (#191): the sub-agents of one of your agent's swarms and what they write in their threads.
 * Read-only: only the swarm writes there. It is read when the view opens and again after every event of a swarm or a
 * message.
 */
export function useSwarmChannel(swarmId: string) {
	const service = useInjected(SwarmsServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const channel = useSwarmChannelRepository(swarmId);
	const changes = useSwarmChangesRepository();
	const load = useLoadStatusRepository(scope, "swarm");

	// biome-ignore lint/correctness/useExhaustiveDependencies: an event of the swarm or its channel (changes) reads it again
	useEffect(() => {
		void scopes.track(scope, "swarm", () => service.loadChannel(swarmId));
	}, [scopes, scope, service, swarmId, changes]);

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	return {
		viewModel: {
			status: channel ? ("ready" as const) : load,
			title: channel?.swarm.title ?? "",
			working: channel?.swarm.working ?? false,
			tone: channel?.swarm.working ? ("accent" as const) : ("neutral" as const),
			subAgents: channel ? swarmSubAgentsViewModel(channel) : [],
		},
		handlers: {
			onRetry: () => void scopes.track(scope, "swarm", () => service.loadChannel(swarmId)),
		},
	};
}
