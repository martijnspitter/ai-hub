import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { formChanged } from "../store/extensions.slice";
import type { FormDraftChange } from "../types/extensions.types";

/** Local command: what was typed into a command's argument form, or the hub's refusal of its run. */
export const ChangeFormCommand = defineCommand<FormDraftChange, void>(
	"change_command_form",
	"local",
);

export const changeFormHandler: CommandHandler<ReturnType<typeof ChangeFormCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(formChanged(command.payload));
};
