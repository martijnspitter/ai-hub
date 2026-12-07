import type { CommandViewItem } from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";
import { useHandoffAgentDetail } from "../use-cases/use-handoff-agent-detail.use-case";

/** The `handoff.agent` view's detail pane: who the agent acts for, its expertise, tags and repos. */
export function HandoffAgentDetailView({ item }: { item: CommandViewItem }) {
	const { viewModel } = useHandoffAgentDetail(item);
	return (
		<section aria-label={translate("handoffs.detail.label")} className="flex flex-col gap-3 p-4">
			<h2 className="font-semibold text-sm">{item.label}</h2>
			{viewModel.owner !== "" && <p className="text-ink-muted text-xs">{viewModel.owner}</p>}
			{viewModel.rows.length === 0 && (
				<p className="text-ink-muted text-sm">{translate("handoffs.detail.none")}</p>
			)}
			{viewModel.rows.map((row) => (
				<div key={row.key} className="flex flex-col gap-0.5">
					<p className="font-medium text-ink-muted text-xs">{row.label}</p>
					<p className="text-sm">{row.value}</p>
				</div>
			))}
		</section>
	);
}
