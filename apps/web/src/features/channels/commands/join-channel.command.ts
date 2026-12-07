import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IChannelsAdapter } from "../adapters/channels.adapter";

/**
 * operationId `join_channel`: joins a channel by name and resolves to the name. Nothing is predicted: your membership
 * arrives as `space.member_joined`.
 */
export const JoinChannelCommand = defineCommand<
	{
		readonly channel: string;
	},
	string
>("join_channel", "remote");

export function createJoinChannelHandler(
	adapter: IChannelsAdapter,
): CommandHandler<ReturnType<typeof JoinChannelCommand>> {
	return async (command) => {
		const name = await adapter.joinChannel(command.payload.channel, idempotencyKeyOf(command));
		return name;
	};
}
