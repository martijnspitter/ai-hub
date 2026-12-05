import { translate } from "@/core/i18n/translate";
import { useUsageLine } from "../use-cases/use-usage-line.use-case";

/** What one session or swarm of your agent used, in a row of the work page: tokens, cache and cost, numbers only. */
export function UsageLineView({ kind, id }: { kind: "session" | "swarm"; id: string }) {
	const { viewModel } = useUsageLine(kind, id);
	const { line } = viewModel;
	if (!viewModel.loaded) {
		return null;
	}
	if (!line) {
		return (
			<p className="text-ink-muted text-sm" data-testid={`usage-${kind}`}>
				{translate("usage.line.none")}
			</p>
		);
	}
	return (
		<p className="flex flex-wrap gap-x-3 text-ink-muted text-sm" data-testid={`usage-${kind}`}>
			<span>{line.tokens}</span>
			{line.cache && <span>{line.cache}</span>}
			<span>{line.cost}</span>
			<span>{line.turns}</span>
		</p>
	);
}
