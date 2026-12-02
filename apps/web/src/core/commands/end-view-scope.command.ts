import { viewScopeEnded } from "../store/view-scope";
import { type CommandHandler, defineCommand } from "./command";

/** Local command: a view unmounted; the state kept for its scope goes. */
export const EndViewScopeCommand = defineCommand<{ scope: string }, void>(
	"end_view_scope",
	"local",
);

export const endViewScopeHandler: CommandHandler<ReturnType<typeof EndViewScopeCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(viewScopeEnded(command.payload.scope));
};
