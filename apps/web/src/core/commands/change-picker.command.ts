import { pickerChanged } from "../store/picker.slice";
import type { PickerId } from "../types/sidebar.types";
import { type CommandHandler, defineCommand } from "./command";

/** Local command: opens one of the sidebar's pickers, or closes the open one (`null`). */
export const ChangePickerCommand = defineCommand<{ readonly picker: PickerId | null }, void>(
	"change_picker",
	"local",
);

export const changePickerHandler: CommandHandler<ReturnType<typeof ChangePickerCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(pickerChanged(command.payload.picker));
};
