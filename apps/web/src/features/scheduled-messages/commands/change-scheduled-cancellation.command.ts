import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { scheduledCancellationChanged } from "../store/scheduled-cancellations.slice";
import type { ScheduledCancellationChange } from "../types/scheduled-message.types";

/** Local command: asks to confirm cancelling a scheduled message, or (`cancellation: null`) drops the question. */
export const ChangeScheduledCancellationCommand = defineCommand<ScheduledCancellationChange, void>(
	"change_scheduled_cancellation",
	"local",
);

export const changeScheduledCancellationHandler: CommandHandler<
	ReturnType<typeof ChangeScheduledCancellationCommand>
> = (command, { dispatch }) => {
	dispatch(scheduledCancellationChanged(command.payload));
};
