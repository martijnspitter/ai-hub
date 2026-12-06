import { drawerChanged } from "../store/layout.slice";
import { type CommandHandler, defineCommand } from "./command";

/** Local command: opens or closes the drawer (the sidebar on a narrow screen). */
export const ChangeDrawerCommand = defineCommand<{ readonly open: boolean }, void>(
	"change_drawer",
	"local",
);

export const changeDrawerHandler: CommandHandler<ReturnType<typeof ChangeDrawerCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(drawerChanged(command.payload.open));
};
