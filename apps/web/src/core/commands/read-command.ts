import type { UnknownAction } from "@reduxjs/toolkit";
import {
	type Command,
	type CommandDefinition,
	type CommandHandler,
	defineCommand,
} from "./command";

/** A read command's definition: the command factory, and `handler(adapter)` for the feature to register. */
export interface ReadCommandDefinition<TAdapter, TPayload, TResult>
	extends CommandDefinition<TPayload, TResult> {
	readonly handler: (adapter: TAdapter) => CommandHandler<Command<TPayload, TResult>>;
}

/** What defines a read: the one adapter call and the one action its result becomes. */
interface ReadSpec<TAdapter, TPayload, TData> {
	/** The operationId (`list_inbox`). */
	readonly type: string;
	/** The one adapter call. */
	readonly read: (adapter: TAdapter, payload: TPayload) => Promise<TData>;
	/** The one action dispatched with what was read; the payload is there for reads kept per request or scope. */
	readonly store: (data: TData, payload: TPayload) => UnknownAction;
}

function define<TAdapter, TPayload, TData, TResult>(
	spec: ReadSpec<TAdapter, TPayload, TData>,
	result: (data: TData) => TResult,
): ReadCommandDefinition<TAdapter, TPayload, TResult> {
	const command = defineCommand<TPayload, TResult>(spec.type, "remote");
	const handler =
		(adapter: TAdapter): CommandHandler<Command<TPayload, TResult>> =>
		async ({ payload }, { dispatch }) => {
			const data = await spec.read(adapter, payload);
			dispatch(spec.store(data, payload));
			return result(data);
		};
	return Object.assign(command, { handler });
}

/**
 * Defines a plain read command (ADR-0018, amended 2026-12-08): the handler calls the adapter, then dispatches once what
 * `store` makes of the result, and a failing adapter dispatches nothing. Resolves to nothing, or to the data with
 * `returns: true`. A command that does more than "call, then dispatch" (a branch before the call, several dispatches, a
 * write) stays a `defineCommand` with its own handler and test. Tested once, in `read-command.test.ts`.
 */
export function defineReadCommand<TAdapter, TPayload = void, TData = unknown>(
	spec: ReadSpec<TAdapter, TPayload, TData> & { readonly returns: true },
): ReadCommandDefinition<TAdapter, TPayload, TData>;
export function defineReadCommand<TAdapter, TPayload = void, TData = unknown>(
	spec: ReadSpec<TAdapter, TPayload, TData> & { readonly returns?: false },
): ReadCommandDefinition<TAdapter, TPayload, void>;
export function defineReadCommand<TAdapter, TPayload, TData>(
	spec: ReadSpec<TAdapter, TPayload, TData> & { readonly returns?: boolean },
): ReadCommandDefinition<TAdapter, TPayload, TData | undefined> {
	return define(spec, (data) => (spec.returns ? data : undefined));
}
