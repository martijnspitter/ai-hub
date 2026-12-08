import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import type { VisualizationDownload } from "@/shared/ui/visualization-viewer";
import { useVisualizationViewerRepository } from "../repositories/use-visualization-viewer.repository";

/** The full-screen viewer of a diagram or chart: what it shows, and its actions. */
export function useVisualizationViewer() {
	const actions = useInjected(ActionServiceToken);
	const viewer = useVisualizationViewerRepository();
	return {
		viewModel: { open: viewer.open, shown: viewer.shown },
		handlers: {
			onClose: () => void actions.runById("visualization.close", contextOf({})),
			onCopy: async (text: string) => {
				const result = await actions.runById("code.copy", contextOf({ text }));
				return result?.ok === true && result.value === true;
			},
			onDownload: (download: VisualizationDownload) =>
				void actions.runById(
					"visualization.download",
					contextOf({
						format: download.format,
						name: download.name,
						svg: download.svg,
						width: String(download.width),
						height: String(download.height),
						background: download.background,
					}),
				),
		},
	};
}
