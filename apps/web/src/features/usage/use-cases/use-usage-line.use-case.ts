import { useUsageRepository } from "../repositories/use-usage.repository";
import { sessionUsage, swarmUsage, usageTotalsViewModel } from "../services/usage.mapper";

/**
 * The usage of one session or one swarm, as the usage last read says (#322). It reads nothing itself: the page's
 * `UsageSummaryView` does, so a list of lines costs one read. Nothing until that read arrived.
 */
export function useUsageLine(kind: "session" | "swarm", id: string) {
	const usage = useUsageRepository();
	const totals = kind === "session" ? sessionUsage(usage, id) : swarmUsage(usage, id);
	return {
		viewModel: {
			loaded: usage !== null,
			line: totals ? usageTotalsViewModel(totals) : null,
		},
	};
}
