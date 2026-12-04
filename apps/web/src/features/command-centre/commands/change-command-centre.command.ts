import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { commandCentreChanged } from "../store/command-centre.slice";
import type { CommandCentreChange } from "../types/command-centre.types";

/** Local command: open or close the command centre or the keyboard help, or change the command centre's search. */
export const ChangeCommandCentreCommand = defineCommand<CommandCentreChange, void>(
	"change_command_centre",
	"local",
);

export const changeCommandCentreHandler: CommandHandler<
	ReturnType<typeof ChangeCommandCentreCommand>
> = (command, { dispatch }) => {
	dispatch(commandCentreChanged(command.payload));
};
