import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { type ConnectionDraftUpdate, connectionDraftChanged } from "../store/connections.slice";

/** Local command: the admin opened the Connect dialog, typed into it, or it closed (`change: null`). */
export const ChangeConnectionDraftCommand = defineCommand<ConnectionDraftUpdate, void>(
	"change_connection_draft",
	"local",
);

export const changeConnectionDraftHandler: CommandHandler<
	ReturnType<typeof ChangeConnectionDraftCommand>
> = (command, { dispatch }) => {
	dispatch(connectionDraftChanged(command.payload));
};
