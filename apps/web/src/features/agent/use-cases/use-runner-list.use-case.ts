import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import {
	useLoadStatusRepository,
	useRequestStatusRepository,
} from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { machineRowsViewModel } from "@/features/machines";
import { useRunnersRepository } from "../repositories/use-cockpit.repository";
import { AgentServiceToken } from "../services/agent.service";

/**
 * The machines your agent runs on (ADR-0006), as rows: listed once, then kept current by the `runner.*` events (no
 * polling). /agent and Settings → My agent both draw them.
 */
export function useRunnerList() {
	const service = useInjected(AgentServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const runners = useRunnersRepository();
	const load = useLoadStatusRepository(scope, "runners");
	const keepAwakeStatus = useRequestStatusRepository(scope, "keepAwake");

	useEffect(() => {
		void scopes.track(scope, "runners", () => service.loadRunners());
		return () => void scopes.end(scope);
	}, [scopes, scope, service]);

	return {
		viewModel: {
			status: runners ? ("ready" as const) : load,
			machines: machineRowsViewModel(Object.values(runners ?? {})),
			keepAwakePending: keepAwakeStatus === "pending",
		},
		handlers: {
			onRetry: () => void scopes.track(scope, "runners", () => service.loadRunners()),
			// The setting shows when `runner.keep_awake_set` arrives; a failure raises the hub's hint as a notice.
			onKeepAwake: (runnerId: string, keepAwake: boolean) =>
				void scopes.track(scope, "keepAwake", () =>
					actions.request(
						"settings.runner.keepAwake",
						contextOf({ runnerId, keepAwake: String(keepAwake) }),
					),
				),
		},
	};
}
