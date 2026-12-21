import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeDiffComparisonCommand } from "../commands/change-diff-comparison.command";
import type { DiffComparisonChange } from "../types/diff-comparison.types";

export interface IDiffComparisonsService {
	/** One change to what a diff on screen keeps about comparing it (the picker open, the hub's last refusal; local). */
	changeComparison(diffId: string, change: DiffComparisonChange): Promise<CommandResult<void>>;
}

export const DiffComparisonsServiceToken =
	createToken<IDiffComparisonsService>("DiffComparisonsService");

export class DiffComparisonsService implements IDiffComparisonsService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	changeComparison(diffId: string, change: DiffComparisonChange): Promise<CommandResult<void>> {
		return this.#bus.execute(ChangeDiffComparisonCommand({ diffId, change }));
	}
}
