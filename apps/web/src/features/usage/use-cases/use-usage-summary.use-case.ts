import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useUsageChangesRepository,
	useUsageRepository,
} from "../repositories/use-usage.repository";
import { usageTotalsViewModel } from "../services/usage.mapper";
import { UsageServiceToken } from "../services/usage.service";

/**
 * What your agent used over the last seven days, in total (#322). It reads the usage when the page opens and again
 * after an event that changes it; the per-session and per-swarm lines (`UsageLineView`) show what this read stored.
 */
export function useUsageSummary() {
	const service = useInjected(UsageServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const usage = useUsageRepository();
	const changes = useUsageChangesRepository();
	const load = useLoadStatusRepository(scope, "usage");

	// biome-ignore lint/correctness/useExhaustiveDependencies: an event that changes the usage (changes) reads it again
	useEffect(() => {
		void scopes.track(scope, "usage", () => service.loadUsage());
	}, [scopes, scope, service, changes]);

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	return {
		viewModel: {
			status: usage ? ("ready" as const) : load,
			total: usage ? usageTotalsViewModel(usage.total) : null,
		},
		handlers: {
			onRetry: () => void scopes.track(scope, "usage", () => service.loadUsage()),
		},
	};
}
