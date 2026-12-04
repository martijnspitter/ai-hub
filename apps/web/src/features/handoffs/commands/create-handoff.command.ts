import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IHandoffsAdapter } from "../adapters/handoffs.adapter";
import type { HandoffRequest } from "../types/handoffs.types";

/**
 * operationId `create_handoff`. Nothing is predicted: the hub posts the handoff's card in the thread and the owner's
 * approval card, and both arrive on the event stream.
 */
export const CreateHandoffCommand = defineCommand<{ request: HandoffRequest }, void>(
	"create_handoff",
	"remote",
);

export function createCreateHandoffHandler(
	adapter: IHandoffsAdapter,
): CommandHandler<ReturnType<typeof CreateHandoffCommand>> {
	return async (command) => {
		await adapter.createHandoff(command.payload.request, idempotencyKeyOf(command));
	};
}
