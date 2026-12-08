import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IDownloadAdapter, VisualizationFile } from "../adapters/download.adapter";

/** Local command: saves the viewer's diagram or chart as an SVG or PNG file. Resolves to whether it could. */
export const DownloadVisualizationCommand = defineCommand<VisualizationFile, boolean>(
	"download_visualization",
	"local",
);

/** The file is not state: the handler dispatches nothing. */
export function createDownloadVisualizationHandler(
	downloads: IDownloadAdapter,
): CommandHandler<ReturnType<typeof DownloadVisualizationCommand>> {
	return (command) => downloads.save(command.payload);
}
