import { type RequestRun, requestStarted } from "../store/requests.slice";
import { type CommandHandler, defineCommand } from "./command";

/** Local command: a request a view started is on its way; it stays pending until this run settles. */
export const StartRequestCommand = defineCommand<RequestRun, void>("start_request", "local");

export const startRequestHandler: CommandHandler<ReturnType<typeof StartRequestCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(requestStarted(command.payload));
};
