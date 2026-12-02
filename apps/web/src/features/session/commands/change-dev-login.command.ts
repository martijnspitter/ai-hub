import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { type DevLoginChange, devLoginChanged } from "../store/dev-login.slice";

/** Local command: the person typed into the dev login form. */
export const ChangeDevLoginCommand = defineCommand<DevLoginChange, void>(
	"change_dev_login",
	"local",
);

export const changeDevLoginHandler: CommandHandler<ReturnType<typeof ChangeDevLoginCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(devLoginChanged(command.payload));
};
