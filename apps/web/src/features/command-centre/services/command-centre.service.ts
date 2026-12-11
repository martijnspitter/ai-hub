import { type ActionContext, contextOf } from "@/core/actions/action";
import type { ActionRegistry } from "@/core/actions/action-registry";
import type { CommandItemAction } from "@/core/actions/command-view";
import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import type { IActionService } from "@/core/services/action.service";
import { searchCommandView } from "@/features/search";
import { ChangeCommandCentreCommand } from "../commands/change-command-centre.command";
import { RememberRecentCommand } from "../commands/remember-recent.command";
import type { CommandCentreChange } from "../types/command-centre.types";

export interface ICommandCentreService {
	change(change: CommandCentreChange): Promise<CommandResult<void>>;
	/**
	 * Runs a listed item (`action:<id>`, `place:<path>`, `result:<path>` for a message): closes the command centre, runs it,
	 * remembers it. `search:<query>` (Search messages for …) drills into the search view with the text instead.
	 */
	run(itemId: string, context: ActionContext): Promise<void>;
	/**
	 * Runs an action a view's item offers (`↵`, `⌘↵`, the action panel): closes the command centre first unless the action
	 * says it stays, then runs the action with the values it carries.
	 */
	runItem(action: CommandItemAction): Promise<void>;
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
		if (kind === "search") {
			await this.#actions.runById(
				"commandCentre.push",
				contextOf({ view: searchCommandView.id, query: target }),
			);
			return;
		}
		// Close first: an action that opens the keyboard help replaces the command centre with it. Running an item
		// finishes the task, so the next opening starts at the root.
		await this.change({ panel: null, reset: true });
		if (kind === "result") {
			await this.#actions.runById("search.openResult", contextOf({ path: target }));
			return;
		}
		if (kind === "place") {
			await this.#actions.runById("nav.open", contextOf({ path: target }));
		} else {
			const action = this.#registry.get(target);
			// What runs knows it was started here (a refusal to close is then asked here too, #584).
			const fromHere = { ...context, data: { ...context.data, origin: "command-centre" } };
			if (!action || (await this.#actions.run(action, fromHere)) === null) {
				return;
			}
		}
		await this.#bus.execute(RememberRecentCommand(itemId));
	}

	async runItem(action: CommandItemAction): Promise<void> {
		if (action.stays !== true) {
			await this.change({ panel: null, reset: true });
		}
		await this.#actions.runById(action.actionId, contextOf(action.data));
	}
}
