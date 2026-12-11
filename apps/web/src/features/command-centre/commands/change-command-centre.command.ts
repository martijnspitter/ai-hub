import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { commandCentreChanged } from "../store/command-centre.slice";
import type { CommandCentreChange } from "../types/command-centre.types";
import { type ChangeStamp, stampChange } from "./stamp-change";

/** Local command: open or close the command centre or the keyboard help, or change the command centre's search. */
export const ChangeCommandCentreCommand = defineCommand<CommandCentreChange, void>(
	"change_command_centre",
	"local",
);

/** The handler stamps the time and the resumable views into the change: the reducer stays pure (#648). */
export const createChangeCommandCentreHandler =
	(stamp: ChangeStamp): CommandHandler<ReturnType<typeof ChangeCommandCentreCommand>> =>
	(command, { dispatch }) => {
		dispatch(commandCentreChanged(stampChange(command.payload, stamp)));
	};
