import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { stopConfirmationChanged } from "../store/work.slice";
import type { StopConfirmation } from "../types/work.types";

/** Local command: a stop waits for the person's confirmation (a dialog), or no longer does (`null`). */
export const ChangeStopConfirmationCommand = defineCommand<
	{ readonly confirmation: StopConfirmation | null },
	void
>("change_stop_confirmation", "local");

export const changeStopConfirmationHandler: CommandHandler<
	ReturnType<typeof ChangeStopConfirmationCommand>
> = (command, { dispatch }) => {
	dispatch(stopConfirmationChanged(command.payload.confirmation));
};
