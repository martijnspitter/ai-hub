import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IStarsAdapter } from "../adapters/stars.adapter";
import { starSet } from "../store/stars.slice";

/**
 * operationId `set_channel_star`: stars a channel for you, or takes the star away. Shows it at once (its one dispatch,
 * taken back by the settler if the hub refuses); `space.star_set` settles it.
 */
export const SetChannelStarCommand = defineCommand<
	{ readonly spaceId: string; readonly starred: boolean },
	void
>("set_channel_star", "remote");

export function createSetChannelStarHandler(
	adapter: IStarsAdapter,
): CommandHandler<ReturnType<typeof SetChannelStarCommand>> {
	return (command, { dispatch }) => {
		dispatch(starSet(command.payload));
		return adapter.setChannelStar(
			command.payload.spaceId,
			command.payload.starred,
			idempotencyKeyOf(command),
		);
	};
}
