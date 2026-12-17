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
import {
	useRunnersRepository,
	useRunnersStaleRepository,
} from "../repositories/use-cockpit.repository";
import { AgentServiceToken, runnersDebounceMs } from "../services/agent.service";

/**
 * The machines your agent runs on (ADR-0006), as rows: listed once, then kept current by the `runner.*` events (no
 * polling). The hub derives each one's health when it reads the runner and no event carries it, so an event that can
 * change it (`runner.inventory_reported`: a daemon's new version or checks) reads the list again after a short pause.
 * /agent and Settings → My agent both draw them.
 */
export function useRunnerList() {
	const service = useInjected(AgentServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const runners = useRunnersRepository();
	const stale = useRunnersStaleRepository();
	const load = useLoadStatusRepository(scope, "runners");
	const keepAwakeStatus = useRequestStatusRepository(scope, "keepAwake");

	useEffect(() => {
		void scopes.track(scope, "runners", () => service.loadRunners());
		return () => void scopes.end(scope);
	}, [scopes, scope, service]);

	useEffect(() => {
		if (!stale) {
			return;
		}
		const wait = setTimeout(() => void service.loadRunnersQuietly(), runnersDebounceMs);
		return () => clearTimeout(wait);
	}, [service, stale]);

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
