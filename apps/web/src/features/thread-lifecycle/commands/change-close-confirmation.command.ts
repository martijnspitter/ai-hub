import { type CommandHandler, defineCommand } from "@/core/commands/command";
import {
	closeConfirmationDismissed,
	closeConfirmationShown,
} from "../store/close-confirmations.slice";
import type { CloseConfirmationChange } from "../types/thread-lifecycle.types";

/** Local command: a close or archive that waits for its confirmation is kept open (dismissed) or was shown. */
export const ChangeCloseConfirmationCommand = defineCommand<CloseConfirmationChange, void>(
	"change_close_confirmation",
	"local",
);

export const changeCloseConfirmationHandler: CommandHandler<
	ReturnType<typeof ChangeCloseConfirmationCommand>
> = (command, { dispatch }) => {
	const { threadId, change } = command.payload;
	dispatch(
		change === "dismiss" ? closeConfirmationDismissed(threadId) : closeConfirmationShown(threadId),
	);
};
