import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IChannelsAdapter } from "../adapters/channels.adapter";

/** operationId `add_reaction`. Nothing is predicted: the change arrives as `reaction.added`. */
export const AddReactionCommand = defineCommand<
	{ readonly messageId: string; readonly emoji: string },
	void
>("add_reaction", "remote");

export function createAddReactionHandler(
	adapter: IChannelsAdapter,
): CommandHandler<ReturnType<typeof AddReactionCommand>> {
	return (command) =>
		adapter.addReaction(
			command.payload.messageId,
			command.payload.emoji,
			idempotencyKeyOf(command),
		);
}
