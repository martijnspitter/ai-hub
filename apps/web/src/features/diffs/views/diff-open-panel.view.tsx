import { translate } from "@/core/i18n/translate";
import type { DiffSearch } from "@/shared/lib/panel";
import { SidePanel } from "@/shared/ui/side-panel";
import { useDiff } from "../use-cases/use-diff.use-case";
import { DiffBodyView } from "./diff-body.view";

/** The panel's frame around one diff: the side panel at about 560px, wide enough for code. */
export function OpenDiffPanelView({
	threadId,
	threadPath,
	diffId,
	search,
}: {
	threadId: string;
	threadPath: string;
	diffId: string;
	search: DiffSearch;
}) {
	const { viewModel, handlers } = useDiff({
		surface: "panel",
		threadId,
		threadPath,
		diffId,
		search,
	});
	return (
		<SidePanel aria-label={translate("diffs.panel.label")} wide sheet contained data-diff-panel>
			<DiffBodyView viewModel={viewModel} handlers={handlers} surface="panel" />
		</SidePanel>
	);
}
