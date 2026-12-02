import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { pendingMessageSettled } from "../store/pending-messages.slice";

/** Local command: records the hub's answer to a post on its pending message (the id, or the problem). */
export const SettlePendingMessageCommand = defineCommand<
	ReturnType<typeof pendingMessageSettled>["payload"],
	void
>("settle_pending_message", "local");

export const settlePendingMessageHandler: CommandHandler<
	ReturnType<typeof SettlePendingMessageCommand>
> = (command, { dispatch }) => {
	dispatch(pendingMessageSettled(command.payload));
};
