import type { CommandViewItem } from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";
import { useStopDetail } from "../use-cases/use-stop-detail.use-case";

function StopDetail({
	item,
	label,
	keys,
}: {
	item: CommandViewItem;
	label: string;
	keys: Parameters<typeof useStopDetail>[1];
}) {
	const { viewModel } = useStopDetail(item, keys);
	return (
		<section aria-label={label} className="flex flex-col gap-3 p-4">
			<h2 className="font-semibold text-sm">{item.label}</h2>
			{viewModel.rows.map((row) => (
				<div key={row.key} className="flex flex-col gap-0.5">
					<p className="font-medium text-ink-muted text-xs">{row.label}</p>
					<p className="whitespace-pre-wrap text-sm">{row.value}</p>
				</div>
			))}
		</section>
	);
}

/** The `work.sessionsToStop` view's detail pane: the thread the session works on and its last activity. */
export function SessionStopDetailView({ item }: { item: CommandViewItem }) {
	return (
		<StopDetail
			item={item}
			label={translate("work.stopView.sessionLabel")}
			keys={["thread", "channel", "repo", "state", "status", "note"]}
		/>
	);
}

/** The `work.subAgentsToStop` view's detail pane: the swarm and the sub-agent's brief. */
export function SubAgentStopDetailView({ item }: { item: CommandViewItem }) {
	return (
		<StopDetail
			item={item}
			label={translate("work.stopView.subAgentLabel")}
			keys={["swarm", "state", "brief"]}
		/>
	);
}
