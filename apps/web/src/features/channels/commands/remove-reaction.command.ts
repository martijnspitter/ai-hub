import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IChannelsAdapter } from "../adapters/channels.adapter";

/** operationId `remove_reaction`. Nothing is predicted: the change arrives as `reaction.removeed`. */
export const RemoveReactionCommand = defineCommand<
	{ readonly messageId: string; readonly emoji: string },
	void
>("remove_reaction", "remote");

export function createRemoveReactionHandler(
	adapter: IChannelsAdapter,
): CommandHandler<ReturnType<typeof RemoveReactionCommand>> {
	return (command) =>
		adapter.removeReaction(
			command.payload.messageId,
			command.payload.emoji,
			idempotencyKeyOf(command),
		);
}
