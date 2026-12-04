import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { recentRemembered } from "../store/command-centre.slice";

/** Local command: an item the person ran from the command centre (`action:<id>`, `place:<path>`) is a recent one. */
export const RememberRecentCommand = defineCommand<string, void>("remember_recent", "local");

export const rememberRecentHandler: CommandHandler<ReturnType<typeof RememberRecentCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(recentRemembered(command.payload));
};
