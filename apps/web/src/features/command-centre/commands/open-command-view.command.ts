import type { CommandHandler } from "@/core/commands/command";
import type { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import { commandCentreChanged } from "../store/command-centre.slice";

/** The handler of `open_command_view` (the command is core's): the command centre opens in the view, with the text. */
export const openCommandViewHandler: CommandHandler<ReturnType<typeof OpenCommandViewCommand>> = (
	command,
	{ dispatch },
) => {
	const { view, query } = command.payload;
	dispatch(
		commandCentreChanged({ panel: "search", view, ...(query !== undefined ? { query } : {}) }),
	);
};
