import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IChannelsAdapter } from "../adapters/channels.adapter";

/** operationId `reopen_thread`. Nothing is predicted: the thread opens again with `thread.reopened`. */
export const ReopenThreadCommand = defineCommand<{ readonly threadId: string }, void>(
	"reopen_thread",
	"remote",
);

export function createReopenThreadHandler(
	adapter: IChannelsAdapter,
): CommandHandler<ReturnType<typeof ReopenThreadCommand>> {
	return (command) => adapter.reopenThread(command.payload.threadId, idempotencyKeyOf(command));
}
