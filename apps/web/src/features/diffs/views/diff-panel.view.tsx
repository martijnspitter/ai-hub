import type { DiffSearch } from "@/shared/lib/panel";
import { useDiffPanel } from "../use-cases/use-diff-panel.use-case";
import { OpenDiffPanelView } from "./diff-open-panel.view";

/**
 * A diff beside its thread (`?panel=diff:<id>`, #443): the same view as the page, in the side panel's frame at about
 * 560px: unified only, one file switcher above the stream. Below `xl` the panel is a sheet over the thread; on a phone the
 * diff opens full width instead. Draws nothing while `?panel=` names no diff.
 */
export function DiffPanelView({
	threadId,
	threadPath,
	panel = "",
	search,
}: {
	threadId: string;
	/** The thread's own path, where the panel opens and where closing it leads. */
	threadPath: string;
	/** `?panel=` as the URL has it. */
	panel?: string | undefined;
	search: DiffSearch;
}) {
	const { viewModel } = useDiffPanel(panel);
	return viewModel.diffId ? (
		<OpenDiffPanelView
			threadId={threadId}
			threadPath={threadPath}
			diffId={viewModel.diffId}
			search={search}
		/>
	) : null;
}
