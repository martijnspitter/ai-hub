import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IChannelsAdapter } from "../adapters/channels.adapter";
import { channelsLoaded } from "../store/snapshots";

/** operationId `list_channels`: seeds the channel list; `channel.created` events keep it live. */
export const ListChannelsCommand = defineCommand<void, void>("list_channels", "remote");

export function createListChannelsHandler(
	adapter: IChannelsAdapter,
): CommandHandler<ReturnType<typeof ListChannelsCommand>> {
	return async (_command, { dispatch }) => {
		dispatch(channelsLoaded(await adapter.listChannels()));
	};
}
