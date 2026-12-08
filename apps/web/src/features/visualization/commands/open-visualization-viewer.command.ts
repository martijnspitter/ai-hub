import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { VisualizationKind } from "@/shared/lib/visualizations";
import { visualizationViewerOpened } from "../store/visualization.slice";

/** Local command: opens a diagram or chart (its kind and source text) in the full-screen viewer. */
export const OpenVisualizationViewerCommand = defineCommand<
	{ readonly kind: VisualizationKind; readonly source: string },
	void
>("open_visualization_viewer", "local");

export const openVisualizationViewerHandler: CommandHandler<
	ReturnType<typeof OpenVisualizationViewerCommand>
> = (command, { dispatch }) => {
	dispatch(visualizationViewerOpened(command.payload));
};
