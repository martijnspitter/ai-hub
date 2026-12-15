import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { newThreadChanged } from "../store/new-thread.slice";
import type { NewThreadDraftChange } from "../types/new-thread.types";

/** Local command: the New thread form of a channel was opened, closed or typed into, or the hub refused what it started. */
export const ChangeNewThreadCommand = defineCommand<NewThreadDraftChange, void>(
	"change_new_thread",
	"local",
);

export const changeNewThreadHandler: CommandHandler<ReturnType<typeof ChangeNewThreadCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(newThreadChanged(command.payload));
};
