import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IStarsAdapter } from "../adapters/stars.adapter";
import { starSet } from "../store/stars.slice";

/** operationId `set_direct_conversation_star`: like `SetChannelStarCommand`, for a direct conversation. */
export const SetDirectConversationStarCommand = defineCommand<
	{ readonly spaceId: string; readonly starred: boolean },
	void
>("set_direct_conversation_star", "remote");

export function createSetDirectConversationStarHandler(
	adapter: IStarsAdapter,
): CommandHandler<ReturnType<typeof SetDirectConversationStarCommand>> {
	return (command, { dispatch }) => {
		dispatch(starSet(command.payload));
		return adapter.setDirectConversationStar(
			command.payload.spaceId,
			command.payload.starred,
			idempotencyKeyOf(command),
		);
	};
}
