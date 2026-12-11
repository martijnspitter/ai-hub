import { type CommandHandler, defineCommand } from "@/core/commands/command";
import {
	type ConnectionRevocationUpdate,
	connectionRevocationChanged,
} from "../store/connections.slice";

/** Local command: asks an admin to confirm revoking a connection, or (`revocation: null`) drops the question. */
export const ChangeConnectionRevocationCommand = defineCommand<ConnectionRevocationUpdate, void>(
	"change_connection_revocation",
	"local",
);

export const changeConnectionRevocationHandler: CommandHandler<
	ReturnType<typeof ChangeConnectionRevocationCommand>
> = (command, { dispatch }) => {
	dispatch(connectionRevocationChanged(command.payload));
};
