import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { visualizationViewerClosed } from "../store/visualization.slice";

/** Local command: closes the full-screen viewer. */
export const CloseVisualizationViewerCommand = defineCommand<void, void>(
	"close_visualization_viewer",
	"local",
);

export const closeVisualizationViewerHandler: CommandHandler<
	ReturnType<typeof CloseVisualizationViewerCommand>
> = (_command, { dispatch }) => {
	dispatch(visualizationViewerClosed());
};
