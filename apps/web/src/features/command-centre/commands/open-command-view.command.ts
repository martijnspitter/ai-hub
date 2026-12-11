import type { CommandHandler } from "@/core/commands/command";
import type { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import { commandCentreChanged } from "../store/command-centre.slice";
import { type ChangeStamp, stampChange } from "./stamp-change";

/**
 * The handler of `open_command_view` (the command is core's): the command centre opens in the view, with the text. It
 * resumes the view when it was on top of what was remembered, and starts fresh in it otherwise (#648).
 */
export const createOpenCommandViewHandler =
	(stamp: ChangeStamp): CommandHandler<ReturnType<typeof OpenCommandViewCommand>> =>
	(command, { dispatch }) => {
		const { view, query } = command.payload;
		dispatch(
			commandCentreChanged(
				stampChange({ panel: "search", view, ...(query !== undefined ? { query } : {}) }, stamp),
			),
		);
	};
