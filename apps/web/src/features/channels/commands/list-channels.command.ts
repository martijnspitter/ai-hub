import { defineReadCommand } from "@/core/commands/read-command";
import type { IChannelsAdapter } from "../adapters/channels.adapter";
import { channelsLoaded } from "../store/snapshots";

/** operationId `list_channels`: seeds the channel list; `channel.created` events keep it live. */
export const ListChannelsCommand = defineReadCommand({
	type: "list_channels",
	read: (a: IChannelsAdapter) => a.listChannels(),
	store: channelsLoaded,
});
