import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IChannelsAdapter } from "../adapters/channels.adapter";
import type { NotifyMode } from "../types/channel.types";

/** operationId `set_thread_notify`. Nothing is predicted: the setting arrives as `thread.notify_set`. */
export const SetThreadNotifyCommand = defineCommand<
	{ readonly threadId: string; readonly mode: NotifyMode },
	void
>("set_thread_notify", "remote");

export function createSetThreadNotifyHandler(
	adapter: IChannelsAdapter,
): CommandHandler<ReturnType<typeof SetThreadNotifyCommand>> {
	return (command) =>
		adapter.setThreadNotify(
			command.payload.threadId,
			command.payload.mode,
			idempotencyKeyOf(command),
		);
}
