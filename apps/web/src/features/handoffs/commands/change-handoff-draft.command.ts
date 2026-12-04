import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { type HandoffDraftChange, handoffDraftChanged } from "../store/handoffs.slice";

/** Local command: the requester opened, closed or typed into the handoff form. */
export const ChangeHandoffDraftCommand = defineCommand<HandoffDraftChange, void>(
	"change_handoff_draft",
	"local",
);

export const changeHandoffDraftHandler: CommandHandler<
	ReturnType<typeof ChangeHandoffDraftCommand>
> = (command, { dispatch }) => {
	dispatch(handoffDraftChanged(command.payload));
};
