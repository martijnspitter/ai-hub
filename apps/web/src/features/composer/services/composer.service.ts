import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeDraftCommand } from "../commands/change-draft.command";
import { ListUsersCommand } from "../commands/list-users.command";
import { RestoreDraftCommand } from "../commands/restore-draft.command";
import type { Draft } from "../types/composer.types";

export interface IComposerService {
	/** Everyone in the org, for @ autocomplete. */
	loadPeople(): Promise<CommandResult<void>>;
	/** The person typed into the composer of a view scope, moved its caret or picked a suggestion. */
	changeDraft(scope: string, change: Partial<Draft>, persistKey?: string): Promise<void>;
	/** A composer opened: brings back the text kept for its key before a reload. */
	loadSavedDraft(scope: string, persistKey: string): Promise<void>;
}

export const ComposerServiceToken = createToken<IComposerService>("ComposerService");

export class ComposerService implements IComposerService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadPeople(): Promise<CommandResult<void>> {
		return this.#bus.execute(ListUsersCommand());
	}

	async changeDraft(scope: string, change: Partial<Draft>, persistKey?: string): Promise<void> {
		await this.#bus.execute(
			ChangeDraftCommand(persistKey ? { scope, change, persistKey } : { scope, change }),
		);
	}

	async loadSavedDraft(scope: string, persistKey: string): Promise<void> {
		await this.#bus.execute(RestoreDraftCommand({ scope, persistKey }));
	}
}
