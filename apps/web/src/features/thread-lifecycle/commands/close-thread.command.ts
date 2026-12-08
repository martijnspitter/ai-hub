import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IThreadLifecycleAdapter } from "../adapters/thread-lifecycle.adapter";
import { closeConfirmationAsked } from "../store/close-confirmations.slice";
import type { LifecyclePayload } from "../types/thread-lifecycle.types";

/**
 * operationId `close_thread`. Nothing is predicted: the thread's new state arrives as `thread.closed`. The hub is asked
 * to refuse while asks are open for you (#584); then the one dispatch is the confirmation that waits for "close anyway".
 */
export const CloseThreadCommand = defineCommand<LifecyclePayload, void>("close_thread", "remote");

export function createCloseThreadHandler(
	adapter: IThreadLifecycleAdapter,
): CommandHandler<ReturnType<typeof CloseThreadCommand>> {
	return async (command, { dispatch }) => {
		const { threadId, anyway = false, origin = "view" } = command.payload;
		const asks = await adapter.closeThread(threadId, anyway, idempotencyKeyOf(command));
		if (asks.length > 0) {
			dispatch(closeConfirmationAsked({ threadId, intent: "close", asks, origin }));
		}
	};
}
