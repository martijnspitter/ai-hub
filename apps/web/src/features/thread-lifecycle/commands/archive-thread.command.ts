import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IThreadLifecycleAdapter } from "../adapters/thread-lifecycle.adapter";
import { closeConfirmationAsked } from "../store/close-confirmations.slice";
import type { LifecyclePayload } from "../types/thread-lifecycle.types";

/**
 * operationId `archive_thread` (#545): puts a thread away from any state. Nothing is predicted: `thread.archived`
 * arrives (after `thread.closed` for an open thread), and the thread leaves the channel list. Asks open for you are
 * confirmed first, as for `CloseThreadCommand`.
 */
export const ArchiveThreadCommand = defineCommand<LifecyclePayload, void>(
	"archive_thread",
	"remote",
);

export function createArchiveThreadHandler(
	adapter: IThreadLifecycleAdapter,
): CommandHandler<ReturnType<typeof ArchiveThreadCommand>> {
	return async (command, { dispatch }) => {
		const { threadId, anyway = false, origin = "view" } = command.payload;
		const asks = await adapter.archiveThread(threadId, anyway, idempotencyKeyOf(command));
		if (asks.length > 0) {
			dispatch(closeConfirmationAsked({ threadId, intent: "archive", asks, origin }));
		}
	};
}
