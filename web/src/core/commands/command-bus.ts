import type { UnknownAction } from "@reduxjs/toolkit";
import { createToken } from "../di/container";
import type {
	AnyCommand,
	CommandDefinition,
	CommandHandler,
	CommandResult,
	HandlerContext,
	ResultOf,
} from "./command";

export type NextMiddleware = (command: AnyCommand) => Promise<CommandResult<unknown>>;

/** Cross-cutting behaviour around every command. Middleware may dispatch; handlers are limited to one dispatch. */
export type Middleware = (
	command: AnyCommand,
	next: NextMiddleware,
) => Promise<CommandResult<unknown>>;

export interface ICommandBus {
	execute<C extends AnyCommand>(command: C): Promise<CommandResult<ResultOf<C>>>;
}

export const CommandBusToken = createToken<ICommandBus>("CommandBus");

export class CommandBus implements ICommandBus {
	readonly #handlers = new Map<string, CommandHandler<AnyCommand>>();
	readonly #run: NextMiddleware;
	readonly #dispatch: (action: UnknownAction) => void;

	/** Middleware runs in order: the first one is the outermost. */
	constructor(dispatch: (action: UnknownAction) => void, middleware: readonly Middleware[] = []) {
		this.#dispatch = dispatch;
		this.#run = middleware.reduceRight<NextMiddleware>(
			(next, current) => (command) => current(command, next),
			(command) => this.#handle(command),
		);
	}

	register<TPayload, TResult>(
		definition: CommandDefinition<TPayload, TResult>,
		handler: CommandHandler<ReturnType<CommandDefinition<TPayload, TResult>>>,
	): this {
		if (this.#handlers.has(definition.type)) {
			throw new Error(`command bus: a handler for ${definition.type} is already registered`);
		}
		this.#handlers.set(definition.type, handler as CommandHandler<AnyCommand>);
		return this;
	}

	execute<C extends AnyCommand>(command: C): Promise<CommandResult<ResultOf<C>>> {
		return this.#run(command) as Promise<CommandResult<ResultOf<C>>>;
	}

	async #handle(command: AnyCommand): Promise<CommandResult<unknown>> {
		const handler = this.#handlers.get(command.type);
		if (!handler) {
			throw new Error(`command bus: no handler registered for ${command.type}`);
		}
		const value = await handler(command, this.#singleDispatchContext(command.type));
		return { ok: true, value };
	}

	#singleDispatchContext(type: string): HandlerContext {
		let dispatched = false;
		return {
			dispatch: (action) => {
				if (dispatched) {
					throw new Error(`command bus: the ${type} handler dispatched more than once`);
				}
				dispatched = true;
				this.#dispatch(action);
			},
		};
	}
}
