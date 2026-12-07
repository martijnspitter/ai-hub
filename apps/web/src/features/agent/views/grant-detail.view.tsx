import type { CommandViewItem } from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";

/** The `agent.grants` view's detail pane: who the grant is for, when, and what it allows. */
export function GrantDetailView({ item }: { item: CommandViewItem }) {
	const detail = item.detail ?? {};
	return (
		<section aria-label={translate("agent.grantView.label")} className="flex flex-col gap-3 p-4">
			<h2 className="font-semibold text-sm">{item.label}</h2>
			<p className="text-sm">
				{translate("agent.grantView.allows", { sender: detail.sender ?? "" })}
			</p>
			<p className="text-ink-muted text-xs">{detail.granted}</p>
			<p className="text-ink-muted text-xs">{detail.expires}</p>
		</section>
	);
}
