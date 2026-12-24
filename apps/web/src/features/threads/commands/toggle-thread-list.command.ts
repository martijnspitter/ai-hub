import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { threadListToggled } from "../store/hidden-thread-lists.slice";

/** Local command: the person hid or showed the thread list beside an open thread (`[`), by the thread page's view scope. */
export const ToggleThreadListCommand = defineCommand<string, void>("toggle_thread_list", "local");

export const toggleThreadListHandler: CommandHandler<ReturnType<typeof ToggleThreadListCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(threadListToggled(command.payload));
};
