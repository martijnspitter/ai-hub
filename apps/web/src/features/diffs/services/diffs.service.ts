import { type CommandResult, withQuietFailure } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { GetDiffCommand } from "../commands/get-diff.command";
import { RecordDiffFailureCommand } from "../commands/record-diff-failure.command";

export interface IDiffsService {
	/**
	 * Reads a diff. A refusal raises no notice (the view says it in place); its problem code is kept for the view.
	 */
	loadDiff(id: string): Promise<CommandResult<void>>;
}

export const DiffsServiceToken = createToken<IDiffsService>("DiffsService");

export class DiffsService implements IDiffsService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	async loadDiff(id: string): Promise<CommandResult<void>> {
		const result = await this.#bus.execute(withQuietFailure(GetDiffCommand({ id })));
		if (!result.ok) {
			await this.#bus.execute(RecordDiffFailureCommand({ id, code: result.failure.code }));
		}
		return result;
	}
}
