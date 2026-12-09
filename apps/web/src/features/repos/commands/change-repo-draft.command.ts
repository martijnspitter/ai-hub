import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { type RepoDraftChange, repoDraftChanged } from "../store/repos.slice";

/** Local command: an admin typed into the Add form of a Repos page (or the form was emptied). */
export const ChangeRepoDraftCommand = defineCommand<RepoDraftChange, void>(
	"change_repo_draft",
	"local",
);

export const changeRepoDraftHandler: CommandHandler<ReturnType<typeof ChangeRepoDraftCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(repoDraftChanged(command.payload));
};
