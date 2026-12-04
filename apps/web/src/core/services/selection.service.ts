import { ChangeSelectionCommand } from "../commands/change-selection.command";
import type { ICommandBus } from "../commands/command-bus";
import { createToken } from "../di/container";
import type { SelectionMove } from "../types/selection.types";

/** The selection of a list (view-scoped state): a `change*` service like a draft's, never an intent. */
export interface ISelectionService {
	/** Moves the selection of the list `scope` owns through `ids`, in the order they are shown. */
	changeSelection(
		scope: string,
		move: SelectionMove,
		ids: readonly string[],
		id?: string,
	): Promise<void>;
}

export const SelectionServiceToken = createToken<ISelectionService>("SelectionService");

export class SelectionService implements ISelectionService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	async changeSelection(
		scope: string,
		move: SelectionMove,
		ids: readonly string[],
		id?: string,
	): Promise<void> {
		await this.#bus.execute(ChangeSelectionCommand({ scope, move, ids, id }));
	}
}
