import type { CommandBus } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { visualizationActions } from "./actions/visualization.action";
import { createDownloadAdapter, DownloadAdapterToken } from "./adapters/download.adapter";
import {
	CloseVisualizationViewerCommand,
	closeVisualizationViewerHandler,
} from "./commands/close-visualization-viewer.command";
import {
	createDownloadVisualizationHandler,
	DownloadVisualizationCommand,
} from "./commands/download-visualization.command";
import {
	OpenVisualizationViewerCommand,
	openVisualizationViewerHandler,
} from "./commands/open-visualization-viewer.command";
import { visualizationReducer } from "./store/visualization.slice";

/** Wires the download adapter and the command handlers into the app container and bus. */
function registerVisualizationFeature(container: Container, bus: CommandBus): void {
	container.register(DownloadAdapterToken, () => createDownloadAdapter());
	bus
		.register(OpenVisualizationViewerCommand, openVisualizationViewerHandler)
		.register(CloseVisualizationViewerCommand, closeVisualizationViewerHandler)
		.register(
			DownloadVisualizationCommand,
			createDownloadVisualizationHandler(container.resolve(DownloadAdapterToken)),
		);
}

/** The feature, as `app/features.ts` lists it. */
export const visualizationFeature = defineFeature({
	name: "visualization",
	reducers: { visualization: visualizationReducer },
	actions: [...visualizationActions],
	register: ({ container, bus }) => registerVisualizationFeature(container, bus),
});
