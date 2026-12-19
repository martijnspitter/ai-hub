import { createToken } from "../di/container";
import type { AnyCommand, Command, CommandDefinition } from "./command";
import type { Middleware } from "./command-bus";
import { NavigateCommand } from "./navigate.command";

/**
 * Where a command that asked to be opened leads: from the command it ran and what it resolved to. Null when the command
 * knows no place (a caller asked for it to be opened without saying where): nothing opens.
 */
export type OpenPathOf<TPayload, TResult> = (payload: TPayload, value: TResult) => string | null;

/**
 * "Run this command, then open the result" is one mechanism (ADR-0018): a command asks for it with `withThenOpen`
 * (`meta.thenOpen`), its feature says where the result lives with `register`, and the then-open middleware executes a
 * `NavigateCommand` through the bus once the command succeeded. A failed command opens nothing.
 */
export class ThenOpenRegistry {
	readonly #paths = new Map<string, OpenPathOf<never, never>>();

	register<TPayload, TResult>(
		definition: CommandDefinition<TPayload, TResult>,
		pathOf: OpenPathOf<TPayload, TResult>,
	): this {
		if (this.#paths.has(definition.type)) {
			throw new Error(`then-open: a path for ${definition.type} is already registered`);
		}
		this.#paths.set(definition.type, pathOf as OpenPathOf<never, never>);
		return this;
	}

	pathOf(command: AnyCommand, value: unknown): string | null {
		const pathOf = this.#paths.get(command.type) as OpenPathOf<unknown, unknown> | undefined;
		return pathOf ? pathOf(command.payload, value) : null;
	}
}

export const ThenOpenRegistryToken = createToken<ThenOpenRegistry>("ThenOpenRegistry");

/** The same command, asking to open its result once it succeeded. */
export function withThenOpen<TPayload, TResult>(
	command: Command<TPayload, TResult>,
): Command<TPayload, TResult> {
	return Object.freeze({
		...command,
		meta: Object.freeze({ ...command.meta, thenOpen: true }),
	});
}

/** `withThenOpen` when an action's context says `open: "true"` (context data is strings only). */
export function thenOpenIf<TPayload, TResult>(
	open: string | undefined,
	command: Command<TPayload, TResult>,
): Command<TPayload, TResult> {
	return open === "true" ? withThenOpen(command) : command;
}

/**
 * Sits outside the problem middleware, so it sees failures as results. `execute` is the bus: the navigation goes
 * through the same command path as any other.
 */
export function createThenOpenMiddleware(
	registry: ThenOpenRegistry,
	execute: (command: ReturnType<typeof NavigateCommand>) => Promise<unknown>,
): Middleware {
	return async (command, next) => {
		const result = await next(command);
		if (command.meta.thenOpen && result.ok) {
			const path = registry.pathOf(command, result.value);
			if (path !== null) {
				await execute(NavigateCommand({ path }));
			}
		}
		return result;
	};
}
