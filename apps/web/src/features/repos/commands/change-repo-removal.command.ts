import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { type RepoRemovalChange, repoRemovalChanged } from "../store/repos.slice";

/** Local command: asks an admin to confirm taking a repo off the list, or (`removal: null`) drops the question. */
export const ChangeRepoRemovalCommand = defineCommand<RepoRemovalChange, void>(
	"change_repo_removal",
	"local",
);

export const changeRepoRemovalHandler: CommandHandler<
	ReturnType<typeof ChangeRepoRemovalCommand>
> = (command, { dispatch }) => {
	dispatch(repoRemovalChanged(command.payload));
};
