import { defineAction } from "@/core/actions/action";
import { CloseVisualizationViewerCommand } from "../commands/close-visualization-viewer.command";
import { DownloadVisualizationCommand } from "../commands/download-visualization.command";
import { OpenVisualizationViewerCommand } from "../commands/open-visualization-viewer.command";

/**
 * A diagram or chart in a message (#551). `visualization.expand` opens it full screen: `kind` and `source`, from its
 * expand button, or from the block under the pointer or focus (`shift+f`). The viewer's own keys (zoom, pan) are the
 * viewer's, like a canvas's; closing, copying (`code.copy`) and saving are actions.
 */
export const visualizationActions = [
	defineAction({
		id: "visualization.expand",
		group: "app",
		label: "actions.visualization.expand",
		where: "visualization",
		keybinding: "shift+f",
		command: ({ data }) =>
			data.source && (data.kind === "mermaid" || data.kind === "vega-lite")
				? OpenVisualizationViewerCommand({ kind: data.kind, source: data.source })
				: null,
	}),
	defineAction({
		id: "visualization.close",
		group: "app",
		label: "actions.visualization.close",
		where: "global",
		command: () => CloseVisualizationViewerCommand(),
	}),
	defineAction({
		id: "visualization.download",
		group: "app",
		label: "actions.visualization.download",
		where: "global",
		command: ({ data }) =>
			(data.format === "svg" || data.format === "png") && data.svg && data.name && data.background
				? DownloadVisualizationCommand({
						format: data.format,
						name: data.name,
						svg: data.svg,
						width: data.width ?? "0",
						height: data.height ?? "0",
						background: data.background,
					})
				: null,
	}),
];
