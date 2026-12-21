import { type CommandResult, withQuietFailure } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { GetThreadCommand } from "@/features/channels";
import type { IDesignsService } from "@/features/designs";
import { GetArtifactContentCommand } from "../commands/get-artifact-content.command";
import { RecordDiffFailureCommand } from "../commands/record-diff-failure.command";

export interface IDiffsService {
	/**
	 * Reads a diff: its artifact (`get_artifact`, with its version chain) and its content (`get_artifact_content`), side
	 * by side. A refusal raises no notice (the view says it in place); its problem code is kept for the view.
	 */
	loadDiff(id: string, threadId: string): Promise<CommandResult<void>>;
}

export const DiffsServiceToken = createToken<IDiffsService>("DiffsService");

export class DiffsService implements IDiffsService {
	readonly #bus: ICommandBus;
	readonly #artifacts: IDesignsService;

	constructor(bus: ICommandBus, artifacts: IDesignsService) {
		this.#bus = bus;
		this.#artifacts = artifacts;
	}

	async loadDiff(id: string, threadId: string): Promise<CommandResult<void>> {
		const [artifact, content] = await Promise.all([
			this.#artifacts.loadArtifact(id),
			this.#bus.execute(withQuietFailure(GetArtifactContentCommand({ id }))),
			// The comments on the diff's lines are messages of its thread (#444); the page has not read it otherwise.
			// Its failure is the thread's own business, not the diff's.
			this.#bus.execute(withQuietFailure(GetThreadCommand({ threadId }))),
		]);
		const result = artifact.ok ? content : artifact;
		if (!result.ok) {
			await this.#bus.execute(RecordDiffFailureCommand({ id, code: result.failure.code }));
		}
		return result;
	}
}
