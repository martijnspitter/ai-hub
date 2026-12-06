import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { mentionStarted } from "../store/drafts.slice";

/** Local command: starts a mention at the end of a composer's draft ("Add someone"), so it suggests people. */
export const StartMentionCommand = defineCommand<{ readonly scope: string }, void>(
	"start_mention",
	"local",
);

export const startMentionHandler: CommandHandler<ReturnType<typeof StartMentionCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(mentionStarted({ scope: command.payload.scope }));
};
