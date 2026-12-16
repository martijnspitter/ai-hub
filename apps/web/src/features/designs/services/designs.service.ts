import { type CommandResult, withQuietFailure } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeDesignViewerCommand } from "../commands/change-design-viewer.command";
import { GetArtifactCommand } from "../commands/get-artifact.command";
import { RecordArtifactFailureCommand } from "../commands/record-artifact-failure.command";
import type { DesignViewerState } from "../types/design.types";

export interface IDesignsService {
	/**
	 * Reads an artifact's metadata and version chain (`get_artifact`). A refusal raises no notice (the tile or the viewer
	 * says it in place); its problem code is kept for them.
	 */
	loadArtifact(id: string): Promise<CommandResult<void>>;
	/** The width preset or the comparison of a full-size view changed. */
	changeViewer(scope: string, change: Partial<DesignViewerState>): Promise<void>;
}

export const DesignsServiceToken = createToken<IDesignsService>("DesignsService");

export class DesignsService implements IDesignsService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	async loadArtifact(id: string): Promise<CommandResult<void>> {
		const result = await this.#bus.execute(withQuietFailure(GetArtifactCommand({ id })));
		if (!result.ok) {
			await this.#bus.execute(RecordArtifactFailureCommand({ id, code: result.failure.code }));
		}
		return result;
	}

	async changeViewer(scope: string, change: Partial<DesignViewerState>): Promise<void> {
		await this.#bus.execute(ChangeDesignViewerCommand({ scope, change }));
	}
}
