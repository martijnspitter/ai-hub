import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeDiffCommentCommand } from "../commands/change-diff-comment.command";
import type { DiffCommentChange } from "../types/anchored-comments.types";

export interface IAnchoredCommentsService {
	/** One step of picking a place in a diff and writing about it (a selection or draft change, local). */
	changeComment(diffId: string, change: DiffCommentChange): Promise<CommandResult<void>>;
}

export const AnchoredCommentsServiceToken =
	createToken<IAnchoredCommentsService>("AnchoredCommentsService");

export class AnchoredCommentsService implements IAnchoredCommentsService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	changeComment(diffId: string, change: DiffCommentChange): Promise<CommandResult<void>> {
		return this.#bus.execute(ChangeDiffCommentCommand({ diffId, change }));
	}
}
