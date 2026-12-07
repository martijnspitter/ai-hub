import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IChannelsAdapter } from "../adapters/channels.adapter";

/**
 * operationId `set_channel_repo`: `repo` is a normalised remote the hub knows, or "" to clear it. Nothing is predicted:
 * the new repo arrives as `channel.repo_set`; an unknown repo is 422 `unknown_repo` and the notice shows its hint.
 */
export const SetChannelRepoCommand = defineCommand<
	{ readonly channelId: string; readonly repo: string },
	void
>("set_channel_repo", "remote");

export function createSetChannelRepoHandler(
	adapter: IChannelsAdapter,
): CommandHandler<ReturnType<typeof SetChannelRepoCommand>> {
	return (command) =>
		adapter.setChannelRepo(
			command.payload.channelId,
			command.payload.repo,
			idempotencyKeyOf(command),
		);
}
