import type { CommandViewItem } from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";

/** The workshop's detail pane: the highlighted sample item, to show how a pane sits beside the list. */
export function WorkshopDemoDetailView({ item }: { item: CommandViewItem }) {
	return (
		<section
			aria-label={translate("workshop.commandView.detail")}
			className="flex flex-col gap-2 p-4"
		>
			<h2 className="font-semibold text-sm">{item.label}</h2>
			<p className="text-ink-muted text-sm">{translate("workshop.commandView.detailBody")}</p>
		</section>
	);
}
