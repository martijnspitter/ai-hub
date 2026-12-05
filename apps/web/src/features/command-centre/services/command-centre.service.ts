import { type ActionContext, contextOf } from "@/core/actions/action";
import type { ActionRegistry } from "@/core/actions/action-registry";
import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import type { IActionService } from "@/core/services/action.service";
import { ChangeCommandCentreCommand } from "../commands/change-command-centre.command";
import { RememberRecentCommand } from "../commands/remember-recent.command";
import type { CommandCentreChange } from "../types/command-centre.types";

export interface ICommandCentreService {
	change(change: CommandCentreChange): Promise<CommandResult<void>>;
	/**
	 * Runs a listed item (`action:<id>`, `place:<path>`, `search:<path>` for all results, `result:<path>` for a
	 * message): closes the command centre, runs it, remembers it (not a search, which is never the same twice).
	 */
	run(itemId: string, context: ActionContext): Promise<void>;
}

export const CommandCentreServiceToken = createToken<ICommandCentreService>("CommandCentreService");

export class CommandCentreService implements ICommandCentreService {
	readonly #bus: ICommandBus;
	readonly #registry: ActionRegistry;
	readonly #actions: IActionService;

	constructor(bus: ICommandBus, registry: ActionRegistry, actions: IActionService) {
		this.#bus = bus;
		this.#registry = registry;
		this.#actions = actions;
	}

	change(change: CommandCentreChange): Promise<CommandResult<void>> {
		return this.#bus.execute(ChangeCommandCentreCommand(change));
	}

	async run(itemId: string, context: ActionContext): Promise<void> {
		const [kind, ...rest] = itemId.split(":");
		const target = rest.join(":");
		// Close first: an action that opens the keyboard help replaces the command centre with it.
		await this.change({ panel: null });
		if (kind === "search" || kind === "result") {
			await this.#actions.runById(
				kind === "search" ? "search.results" : "search.openResult",
				contextOf({ path: target }),
			);
			return;
		}
		if (kind === "place") {
			await this.#actions.runById("nav.open", contextOf({ path: target }));
		} else {
			const action = this.#registry.get(target);
			if (!action || (await this.#actions.run(action, context)) === null) {
				return;
			}
		}
		await this.#bus.execute(RememberRecentCommand(itemId));
	}
}
