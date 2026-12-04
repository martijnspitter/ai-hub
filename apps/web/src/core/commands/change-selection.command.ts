import { selectionChanged } from "../store/selection.slice";
import type { SelectionChange } from "../types/selection.types";
import { type CommandHandler, defineCommand } from "./command";

/**
 * Local command: the selection of a list changes (`j`/`k`/`g g`/`G`, a click, focus arriving). The list is a view
 * scope; the move is decided by the reducer from the items' order, so the handler only dispatches.
 */
export const ChangeSelectionCommand = defineCommand<SelectionChange, void>(
	"change_selection",
	"local",
);

export const changeSelectionHandler: CommandHandler<ReturnType<typeof ChangeSelectionCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(selectionChanged(command.payload));
};
