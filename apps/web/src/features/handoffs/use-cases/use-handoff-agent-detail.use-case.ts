import type { CommandViewItem } from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";

/** The detail pane of the `handoff.agent` view: the highlighted agent's profile summary, the parts it has. */
export function useHandoffAgentDetail(item: CommandViewItem) {
	const detail = item.detail ?? {};
	const rows = [
		{ key: "expertise", label: translate("handoffs.detail.expertise"), value: detail.expertise },
		{ key: "description", label: translate("handoffs.detail.about"), value: detail.description },
		{ key: "tags", label: translate("handoffs.detail.tags"), value: detail.tags },
		{ key: "repos", label: translate("handoffs.detail.repos"), value: detail.repos },
	].filter((row): row is { key: string; label: string; value: string } => !!row.value);
	return {
		viewModel: {
			owner: detail.owner ? translate("handoffs.owner", { owner: detail.owner }) : "",
			rows,
		},
	};
}
