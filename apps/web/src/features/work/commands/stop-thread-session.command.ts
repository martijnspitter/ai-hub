import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IWorkAdapter } from "../adapters/work.adapter";

/**
 * operationId `stop_thread_session`: you ask for a session of your agent to stop (#191). Nothing is predicted: the
 * hub's `thread_session.stop_requested` / `released` event tells the overview to read the work again.
 */
export const StopThreadSessionCommand = defineCommand<{ readonly sessionId: string }, void>(
	"stop_thread_session",
	"remote",
);

export function createStopThreadSessionHandler(
	adapter: IWorkAdapter,
): CommandHandler<ReturnType<typeof StopThreadSessionCommand>> {
	return (command) =>
		adapter.stopThreadSession(command.payload.sessionId, idempotencyKeyOf(command));
}
