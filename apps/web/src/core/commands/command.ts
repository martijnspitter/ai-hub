import type { UnknownAction } from "@reduxjs/toolkit";

/**
 * `local` commands change UI state and dispatch to the store directly. `remote` commands call the API adapter; the
 * real state change arrives only through the event stream (ADR-0018).
 */
export type CommandKind = "local" | "remote";

interface CommandMeta {
	/** Stamped on remote commands by the idempotency middleware; sent as `Idempotency-Key` on POSTs. */
	readonly idempotencyKey?: string;
	/** A background read: when it fails, the problem middleware raises no notice (the caller shows its own state). */
	readonly quietFailure?: boolean;
	/** Open the result once the command succeeded (`withThenOpen`; the feature registers where it lives). */
	readonly thenOpen?: boolean;
}

declare const resultType: unique symbol;

/** An immutable intent. `type` is the API operationId for remote commands (`get_server_info`). */
export interface Command<TPayload = unknown, TResult = unknown> {
	readonly type: string;
	readonly kind: CommandKind;
	readonly payload: TPayload;
	readonly meta: CommandMeta;
	/** Type-level only: what the handler resolves to. */
	readonly [resultType]?: TResult;
}

export type AnyCommand = Command<unknown, unknown>;

export type ResultOf<C> = C extends Command<unknown, infer TResult> ? TResult : never;

/** A typed failure, produced by the problem middleware from API problem+json or an unreachable hub. */
export interface CommandFailure {
	readonly code: string;
	readonly title: string;
	readonly hint?: string;
	readonly status?: number;
	/** What went wrong this time, as the hub said it (the problem's `detail`). */
	readonly detail?: string;
	/** The parts of the input the problem names (its `errors`): a JSON pointer each, e.g. `/args/ticket`. */
	readonly fields?: CommandFieldError[];
}

/** One part of the input a failure is about (a problem's `errors[]`). */
interface CommandFieldError {
	readonly field: string;
	readonly code: string;
	readonly detail: string;
}

export type CommandResult<T> =
	| { readonly ok: true; readonly value: T }
	| { readonly ok: false; readonly failure: CommandFailure };

export interface HandlerContext {
	/** At most one call per handler execution: the bus throws on a second dispatch. */
	readonly dispatch: (action: UnknownAction) => void;
}

export type CommandHandler<C extends AnyCommand> = (
	command: C,
	context: HandlerContext,
) => Promise<ResultOf<C>> | ResultOf<C>;

export interface CommandDefinition<TPayload, TResult> {
	(payload: TPayload): Command<TPayload, TResult>;
	readonly type: string;
	readonly kind: CommandKind;
}

/** Defines a command type and returns its (frozen) factory: `GetServerInfoCommand()`. */
export function defineCommand<TPayload, TResult>(
	type: string,
	kind: CommandKind,
): CommandDefinition<TPayload, TResult> {
	const create = (payload: TPayload): Command<TPayload, TResult> =>
		Object.freeze({ type, kind, payload, meta: Object.freeze({}) });
	return Object.assign(create, { type, kind });
}

/** The same command with a given idempotency key: retrying a write with its first key makes the hub apply it once. */
export function withIdempotencyKey<C extends AnyCommand>(command: C, idempotencyKey: string): C {
	return Object.freeze({ ...command, meta: Object.freeze({ ...command.meta, idempotencyKey }) });
}

/** The same command as a background read: its failure raises no notice. */
export function withQuietFailure<C extends AnyCommand>(command: C): C {
	return Object.freeze({
		...command,
		meta: Object.freeze({ ...command.meta, quietFailure: true }),
	});
}

/** The idempotency key the middleware stamped on a remote command; handlers send it as `Idempotency-Key`. */
export function idempotencyKeyOf(command: AnyCommand): string {
	const key = command.meta.idempotencyKey;
	if (key === undefined) {
		throw new Error(
			`${command.type}: no idempotency key (is the idempotency middleware installed?)`,
		);
	}
	return key;
}
