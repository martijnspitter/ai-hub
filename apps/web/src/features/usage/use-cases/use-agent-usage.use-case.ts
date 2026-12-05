import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useUsageChangesRepository,
	useUsageRepository,
} from "../repositories/use-usage.repository";
import { usageDaysViewModel, usageTotalsViewModel } from "../services/usage.mapper";
import { UsageServiceToken } from "../services/usage.service";

/**
 * Your agent's usage per day and for the week, for Settings → My agent (#322). Read when the page opens and again after
 * an event that changes it; only you and your agent see it (the hub decides).
 */
export function useAgentUsage() {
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
			week: usage ? usageTotalsViewModel(usage.total) : null,
			days: usage ? usageDaysViewModel(usage, Date.now()) : [],
		},
		handlers: {
			onRetry: () => void scopes.track(scope, "usage", () => service.loadUsage()),
		},
	};
}
