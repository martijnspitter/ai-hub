import type { ActionContext, ActionDefinition } from "../actions/action";
import type { ActionRegistry } from "../actions/action-registry";
import type { CommandResult } from "../commands/command";
import type { ICommandBus } from "../commands/command-bus";
import { PublishActionContextCommand } from "../commands/publish-action-context.command";
import { createToken } from "../di/container";

export interface IActionService {
	/** Runs an action: creates its one command from `context` and executes it on the bus. Null when it can't. */
	run(action: ActionDefinition, context: ActionContext): Promise<CommandResult<unknown> | null>;
	/** Runs the registered action `id` (a button's click): the same as `run`. Null when it is unknown or can't run. */
	runById(id: string, context: ActionContext): Promise<CommandResult<unknown> | null>;
	/**
	 * Runs the registered action `id` as a request a view tracks (`IViewScopeService.track`): the same as `runById`,
	 * but an action that can't run (its command can't be made from the context) is a failed result, never null.
	 */
	request<T>(id: string, context: ActionContext): Promise<CommandResult<T>>;
	/** A view tells the action system what is on screen (see `PublishActionContextCommand`). */
	publish(
		scope: string,
		contexts: readonly string[],
		data?: Readonly<Record<string, string>>,
	): Promise<void>;
}

export const ActionServiceToken = createToken<IActionService>("ActionService");

/**
 * The one way an action runs, for a button, a menu, a keybinding and the command centre alike: its command goes
 * through the bus and its middleware to its handler, so none of them can behave differently.
 */
export class ActionService implements IActionService {
	readonly #bus: ICommandBus;
	readonly #registry: ActionRegistry;

	constructor(bus: ICommandBus, registry: ActionRegistry) {
		this.#bus = bus;
		this.#registry = registry;
	}

	async runById(id: string, context: ActionContext): Promise<CommandResult<unknown> | null> {
		const action = this.#registry.get(id);
		return action ? this.run(action, context) : null;
	}

	async request<T>(id: string, context: ActionContext): Promise<CommandResult<T>> {
		const result = await this.runById(id, context);
		return (
			(result as CommandResult<T> | null) ?? {
				ok: false,
				failure: { code: "action_unavailable", title: id },
			}
		);
	}

	async run(
		action: ActionDefinition,
		context: ActionContext,
	): Promise<CommandResult<unknown> | null> {
		const command = action.command(context);
		return command === null ? null : this.#bus.execute(command);
	}

	async publish(
		scope: string,
		contexts: readonly string[],
		data: Readonly<Record<string, string>> = {},
	): Promise<void> {
		await this.#bus.execute(PublishActionContextCommand({ scope, contexts, data }));
	}
}
