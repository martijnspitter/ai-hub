import type { Middleware } from "../commands/command-bus";

/**
 * Stamps a client id on every remote command that doesn't have one yet. Handlers send it as `Idempotency-Key` on POSTs
 * (required by the API, ADR-0016) and use it as the optimistic id. Retrying the same command reuses the key.
 */
export function createIdempotencyMiddleware(
	newId: () => string = () => crypto.randomUUID(),
): Middleware {
	return (command, next) => {
		if (command.kind !== "remote" || command.meta.idempotencyKey !== undefined) {
			return next(command);
		}
		return next(
			Object.freeze({
				...command,
				meta: Object.freeze({ ...command.meta, idempotencyKey: newId() }),
			}),
		);
	};
}
