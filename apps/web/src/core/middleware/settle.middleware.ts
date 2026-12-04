import type { UnknownAction } from "@reduxjs/toolkit";
import type { AnyCommand, CommandResult } from "../commands/command";
import type { Middleware } from "../commands/command-bus";

/** What a command's outcome changes in the store: the action to dispatch once it has settled, or null. */
export type Settler = (command: AnyCommand, result: CommandResult<unknown>) => UnknownAction | null;

/**
 * Records the outcome of commands whose handler already used its one dispatch for an optimistic change (a message
 * that is sending): once the command settles, ok or failed, the settler of its type says what to dispatch. It sits
 * outside the problem middleware, so it sees failures as results.
 */
export function createSettleMiddleware(
	dispatch: (action: UnknownAction) => void,
	settlers: Readonly<Record<string, Settler>>,
): Middleware {
	return async (command, next) => {
		const result = await next(command);
		const action = settlers[command.type]?.(command, result) ?? null;
		if (action) {
			dispatch(action);
		}
		return result;
	};
}
