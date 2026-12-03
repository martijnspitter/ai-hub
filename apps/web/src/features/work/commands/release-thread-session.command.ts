import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IWorkAdapter } from "../adapters/work.adapter";

/**
 * operationId `release_thread_session`: you stop a session of your agent that no process holds. Nothing is predicted:
 * the `thread_session.released` event tells the overview to read the work again.
 */
export const ReleaseThreadSessionCommand = defineCommand<{ readonly sessionId: string }, void>(
	"release_thread_session",
	"remote",
);

export function createReleaseThreadSessionHandler(
	adapter: IWorkAdapter,
): CommandHandler<ReturnType<typeof ReleaseThreadSessionCommand>> {
	return (command) =>
		adapter.releaseThreadSession(command.payload.sessionId, idempotencyKeyOf(command));
}
