import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IChannelsAdapter } from "../adapters/channels.adapter";

/** operationId `close_thread`. Nothing is predicted: the thread's new state arrives as `thread.closed`. */
export const CloseThreadCommand = defineCommand<{ readonly threadId: string }, void>(
	"close_thread",
	"remote",
);

export function createCloseThreadHandler(
	adapter: IChannelsAdapter,
): CommandHandler<ReturnType<typeof CloseThreadCommand>> {
	return (command) => adapter.closeThread(command.payload.threadId, idempotencyKeyOf(command));
}
