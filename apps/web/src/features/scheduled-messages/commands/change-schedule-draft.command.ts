import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { scheduleDraftChanged } from "../store/schedule-drafts.slice";
import type { ScheduleDraftChange } from "../types/scheduled-message.types";

/** Local command: a time picker opened or closed, or what is chosen or typed in it changed. */
export const ChangeScheduleDraftCommand = defineCommand<ScheduleDraftChange, void>(
	"change_schedule_draft",
	"local",
);

export const changeScheduleDraftHandler: CommandHandler<
	ReturnType<typeof ChangeScheduleDraftCommand>
> = (command, { dispatch }) => {
	dispatch(scheduleDraftChanged(command.payload));
};
