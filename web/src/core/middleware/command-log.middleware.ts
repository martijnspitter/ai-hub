import type { Middleware } from "../commands/command-bus";

export interface CommandLogEntry {
	readonly type: string;
	readonly kind: string;
	readonly outcome: "ok" | "failed" | "threw";
	readonly durationMs: number;
}

/**
 * Dev-only command log. Logs type, outcome and duration, never payloads: they can hold message text the user hasn't
 * sent yet, and the console ends up in screenshots and bug reports.
 */
export function createCommandLogMiddleware(
	log: (entry: CommandLogEntry) => void,
	now: () => number = () => performance.now(),
): Middleware {
	return async (command, next) => {
		const started = now();
		const entry = (outcome: CommandLogEntry["outcome"]): CommandLogEntry => ({
			type: command.type,
			kind: command.kind,
			outcome,
			durationMs: Math.round(now() - started),
		});
		try {
			const result = await next(command);
			log(entry(result.ok ? "ok" : "failed"));
			return result;
		} catch (error) {
			log(entry("threw"));
			throw error;
		}
	};
}
