import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { designViewerChanged } from "../store/design-viewers.slice";
import type { DesignViewerChange } from "../types/design.types";

/** Local command: the width preset or the comparison of a full-size view changed. */
export const ChangeDesignViewerCommand = defineCommand<DesignViewerChange, void>(
	"change_design_viewer",
	"local",
);

export const changeDesignViewerHandler: CommandHandler<
	ReturnType<typeof ChangeDesignViewerCommand>
> = (command, { dispatch }) => {
	dispatch(designViewerChanged(command.payload));
};
