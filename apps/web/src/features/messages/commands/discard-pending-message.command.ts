import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { pendingMessageDiscarded } from "../store/pending-messages.slice";

/** Local command: drops a message the hub refused. */
export const DiscardPendingMessageCommand = defineCommand<{ readonly clientId: string }, void>(
	"discard_pending_message",
	"local",
);

export const discardPendingMessageHandler: CommandHandler<
	ReturnType<typeof DiscardPendingMessageCommand>
> = (command, { dispatch }) => {
	dispatch(pendingMessageDiscarded(command.payload.clientId));
};
