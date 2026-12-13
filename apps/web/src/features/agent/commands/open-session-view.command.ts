import type { IClipboardAdapter } from "@/core/adapters/clipboard.adapter";
import { HubApiProblem } from "@/core/adapters/hub-api.adapter";
import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IAgentAdapter } from "../adapters/agent.adapter";
import { copySessionTail } from "./copy-session-tail.command";

/**
 * operationId `open_session_view` (#706): asks the runner that ran a session to open a live terminal view of it. The
 * answer ("Opened in Rex: AI Hub", or why it failed) arrives as `runner.view_answered` on the event stream, never from
 * here. `runnerName` is where "Copy terminal command" would run, for the fallback. Resolves to whether the hub took it.
 */
export const OpenSessionViewCommand = defineCommand<
	{ readonly sessionId: string; readonly runnerName: string },
	boolean
>("open_session_view", "remote");

/** The hub's refusal when the session's runner reports no viewer any more (Rex went away since its last report). */
const CANNOT_OPEN_VIEWS = "runner_cannot_open_views";

/**
 * A 409 `runner_cannot_open_views` is no error for the person: the handler falls back to copying the command (the
 * copy's own toast is the one dispatch). Any other problem goes on to the problem middleware.
 */
export function createOpenSessionViewHandler(
	adapter: IAgentAdapter,
	clipboard: IClipboardAdapter,
): CommandHandler<ReturnType<typeof OpenSessionViewCommand>> {
	return async (command, { dispatch }) => {
		const { sessionId, runnerName } = command.payload;
		try {
			await adapter.openSessionView(sessionId, idempotencyKeyOf(command));
			return true;
		} catch (error) {
			if (error instanceof HubApiProblem && error.problem.code === CANNOT_OPEN_VIEWS) {
				dispatch((await copySessionTail(clipboard, sessionId, runnerName)).notice);
				return false;
			}
			throw error;
		}
	};
}
