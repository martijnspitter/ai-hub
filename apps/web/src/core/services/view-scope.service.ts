import type { CommandResult } from "../commands/command";
import type { ICommandBus } from "../commands/command-bus";
import { EndViewScopeCommand } from "../commands/end-view-scope.command";
import { SettleRequestCommand } from "../commands/settle-request.command";
import { StartRequestCommand } from "../commands/start-request.command";
import { createToken } from "../di/container";

/**
 * State a use case keeps for one view, by the view's scope (`useId()`), lives until the view unmounts and ends the
 * scope. This service keeps the status of the requests the view started (`useRequestStatusRepository`).
 */
export interface IViewScopeService {
	/** Runs a request and keeps its status as `name` in the scope; an older run's answer is ignored. */
	track<T>(
		scope: string,
		name: string,
		request: () => Promise<CommandResult<T>>,
	): Promise<CommandResult<T>>;
	/** The view unmounted: drops everything kept for its scope. */
	end(scope: string): Promise<void>;
}

export const ViewScopeServiceToken = createToken<IViewScopeService>("ViewScopeService");

export class ViewScopeService implements IViewScopeService {
	readonly #bus: ICommandBus;
	readonly #newId: () => string;

	constructor(bus: ICommandBus, newId: () => string = () => crypto.randomUUID()) {
		this.#bus = bus;
		this.#newId = newId;
	}

	async track<T>(
		scope: string,
		name: string,
		request: () => Promise<CommandResult<T>>,
	): Promise<CommandResult<T>> {
		const run = this.#newId();
		await this.#bus.execute(StartRequestCommand({ scope, name, run }));
		const result = await request();
		await this.#bus.execute(SettleRequestCommand({ scope, name, run, ok: result.ok }));
		return result;
	}

	async end(scope: string): Promise<void> {
		await this.#bus.execute(EndViewScopeCommand({ scope }));
	}
}
