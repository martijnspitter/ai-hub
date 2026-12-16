import { type CommandHandler, defineCommand } from "@/core/commands/command";
import {
	type AskConfirmationChange,
	askConfirmationChanged,
} from "../store/ask-confirmations.slice";

/** Local command: an answer that can't be undone waits for its confirmation, or no longer does. */
export const ChangeAskConfirmationCommand = defineCommand<AskConfirmationChange, void>(
	"change_ask_confirmation",
	"local",
);

export const changeAskConfirmationHandler: CommandHandler<
	ReturnType<typeof ChangeAskConfirmationCommand>
> = (command, { dispatch }) => {
	dispatch(askConfirmationChanged(command.payload));
};
