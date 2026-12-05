import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IChannelsAdapter } from "../adapters/channels.adapter";
import type { NotifyMode } from "../types/channel.types";

/** operationId `set_channel_notify`. Nothing is predicted: the setting arrives as `space.notify_set`. */
export const SetChannelNotifyCommand = defineCommand<
	{ readonly channelId: string; readonly mode: NotifyMode },
	void
>("set_channel_notify", "remote");

export function createSetChannelNotifyHandler(
	adapter: IChannelsAdapter,
): CommandHandler<ReturnType<typeof SetChannelNotifyCommand>> {
	return (command) =>
		adapter.setChannelNotify(
			command.payload.channelId,
			command.payload.mode,
			idempotencyKeyOf(command),
		);
}
