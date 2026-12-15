import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { type DraftAppend, textAppended } from "../store/drafts.slice";

/** Local command: text at the end of a composer's draft, the caret after it: "Add someone"'s `@`, or a quote (#752). */
export const AppendToDraftCommand = defineCommand<DraftAppend, void>("append_to_draft", "local");

export const appendToDraftHandler: CommandHandler<ReturnType<typeof AppendToDraftCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(textAppended(command.payload));
};
