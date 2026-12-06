import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { activityLimitChanged } from "../store/thread-overview.slice";

/** Local command: the panel asks for more (or fewer) activity entries of a thread ("Show more"). */
export const ChangeActivityLimitCommand = defineCommand<
	{ readonly threadId: string; readonly limit: number },
	void
>("change_activity_limit", "local");

export function createChangeActivityLimitHandler(): CommandHandler<
	ReturnType<typeof ChangeActivityLimitCommand>
> {
	return (command, { dispatch }) => {
		dispatch(activityLimitChanged(command.payload));
	};
}
