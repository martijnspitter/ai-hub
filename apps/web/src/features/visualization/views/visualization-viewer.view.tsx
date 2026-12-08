import { translate } from "@/core/i18n/translate";
import type { VisualizationKind } from "@/shared/lib/visualizations";
import {
	VisualizationViewer,
	type VisualizationViewerLabels,
} from "@/shared/ui/visualization-viewer";
import { useVisualizationViewer } from "../use-cases/use-visualization-viewer.use-case";

const titles = {
	mermaid: "visualization.title.mermaid",
	"vega-lite": "visualization.title.vegaLite",
} as const satisfies Record<VisualizationKind, string>;

/** The viewer's translated copy (the workshop shows the viewer too). Built on use, after the translations are registered. */
export function visualizationViewerLabels(): VisualizationViewerLabels {
	return {
		title: (kind) => translate(titles[kind]),
		close: translate("visualization.close"),
		area: translate("visualization.area"),
		zoomIn: translate("visualization.zoomIn"),
		zoomOut: translate("visualization.zoomOut"),
		fit: translate("visualization.fit"),
		actualSize: translate("visualization.actualSize"),
		zoom: translate("visualization.zoom"),
		zoomLevel: (percent) => translate("visualization.zoomLevel", { percent }),
		actualSizeMark: translate("visualization.actualSizeMark"),
		copySource: translate("visualization.copySource"),
		sourceCopied: translate("visualization.sourceCopied"),
		downloadSvg: translate("visualization.downloadSvg"),
		downloadPng: translate("visualization.downloadPng"),
		diagramFailed: (reason) => translate("markdown.diagramFailed", { reason }),
		chartFailed: translate("markdown.chartFailed"),
		chartRefused: translate("markdown.chartRefused"),
	};
}

/** The full-screen viewer, mounted once in the app shell: any diagram or chart in any message opens it. */
export function VisualizationViewerView() {
	const { viewModel, handlers } = useVisualizationViewer();
	return viewModel.shown ? (
		<VisualizationViewer
			open={viewModel.open}
			onOpenChange={(open) => !open && handlers.onClose()}
			kind={viewModel.shown.kind}
			source={viewModel.shown.source}
			labels={visualizationViewerLabels()}
			onCopy={handlers.onCopy}
			onDownload={handlers.onDownload}
		/>
	) : null;
}
