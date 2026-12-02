import { type RequestRun, requestSettled } from "../store/requests.slice";
import { type CommandHandler, defineCommand } from "./command";

/** Local command: a request a view started answered; it counts only if it is the request's latest run. */
export const SettleRequestCommand = defineCommand<RequestRun & { readonly ok: boolean }, void>(
	"settle_request",
	"local",
);

export const settleRequestHandler: CommandHandler<ReturnType<typeof SettleRequestCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(requestSettled(command.payload));
};
