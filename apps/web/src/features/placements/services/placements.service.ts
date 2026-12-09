import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangePlacementDraftCommand } from "../commands/change-placement-draft.command";
import { ListRunnerPlacementsCommand } from "../commands/list-runner-placements.command";
import type { PlacementDraft } from "../types/placements.types";

export interface IPlacementsService {
	/** Reads where each of these runners works in each org repo; fails with the first runner that failed. */
	loadPlacements(runnerIds: readonly string[]): Promise<CommandResult<void>>;
	/** A row's controls were changed (`null`: the change was dropped). */
	changeDraft(
		scope: string,
		key: string,
		change: PlacementDraft | null,
	): Promise<CommandResult<void>>;
}

export const PlacementsServiceToken = createToken<IPlacementsService>("PlacementsService");

export class PlacementsService implements IPlacementsService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	async loadPlacements(runnerIds: readonly string[]): Promise<CommandResult<void>> {
		const results = await Promise.all(
			runnerIds.map((runnerId) => this.#bus.execute(ListRunnerPlacementsCommand({ runnerId }))),
		);
		return results.find((result) => !result.ok) ?? { ok: true, value: undefined };
	}

	changeDraft(
		scope: string,
		key: string,
		change: PlacementDraft | null,
	): Promise<CommandResult<void>> {
		return this.#bus.execute(ChangePlacementDraftCommand({ scope, key, change }));
	}
}
