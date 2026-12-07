import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import { paths } from "@/shared/lib/paths";
import type { IChannelsAdapter } from "../adapters/channels.adapter";

/**
 * operationId `join_channel`: joins a channel by name and resolves to the name. Nothing is predicted: your membership
 * arrives as `space.member_joined`.
 */
export const JoinChannelCommand = defineCommand<
	{
		readonly channel: string;
		/** Open the channel once you have joined it (the command centre's channels view). */
		readonly open?: boolean;
	},
	string
>("join_channel", "remote");

export function createJoinChannelHandler(
	adapter: IChannelsAdapter,
	navigate: (path: string) => void = () => undefined,
): CommandHandler<ReturnType<typeof JoinChannelCommand>> {
	return async (command) => {
		const name = await adapter.joinChannel(command.payload.channel, idempotencyKeyOf(command));
		if (command.payload.open) {
			navigate(paths.channel(name));
		}
		return name;
	};
}
