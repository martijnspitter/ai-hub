import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { type AskContextChange, askContextChanged } from "../store/ask-contexts.slice";

/** Local command (#621): the person opened or closed the context of an ask (`Show context`, `space`). */
export const ChangeAskContextCommand = defineCommand<AskContextChange, void>(
	"change_ask_context",
	"local",
);

export const changeAskContextHandler: CommandHandler<ReturnType<typeof ChangeAskContextCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(askContextChanged(command.payload));
};
