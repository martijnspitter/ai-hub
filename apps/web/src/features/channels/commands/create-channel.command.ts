import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IChannelsAdapter } from "../adapters/channels.adapter";

/**
 * operationId `create_channel`: creates a channel, joins you to it and resolves to its name (normalised by the hub).
 * The channel and your membership arrive as `channel.created` and `space.member_joined`.
 */
export const CreateChannelCommand = defineCommand<
	{
		readonly name: string;
		readonly topic: string;
	},
	string
>("create_channel", "remote");

export function createCreateChannelHandler(
	adapter: IChannelsAdapter,
): CommandHandler<ReturnType<typeof CreateChannelCommand>> {
	return async (command) => {
		const name = await adapter.createChannel(
			command.payload.name,
			command.payload.topic,
			idempotencyKeyOf(command),
		);
		return name;
	};
}
