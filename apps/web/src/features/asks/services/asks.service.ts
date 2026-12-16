import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeAskConfirmationCommand } from "../commands/change-ask-confirmation.command";
import { ChangeAskNoteCommand } from "../commands/change-ask-note.command";
import { GetAskCommand } from "../commands/get-ask.command";
import type { AskConfirmation, AskNoteDraft } from "../types/ask.types";

export interface IAsksService {
	/** Reads an ask by id, for what it carries (`get_ask`). */
	loadAsk(askId: string): Promise<CommandResult<void>>;
	/** An answer that can't be undone waits for its confirmation in a view scope; null when none does any more. */
	changeConfirmation(scope: string, confirmation: AskConfirmation | null): Promise<void>;
	/** The note typed for an ask's answer (#406): a draft, sent with the answer. */
	changeNote(askId: string, change: Partial<AskNoteDraft>): Promise<void>;
}

export const AsksServiceToken = createToken<IAsksService>("AsksService");

export class AsksService implements IAsksService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadAsk(askId: string): Promise<CommandResult<void>> {
		return this.#bus.execute(GetAskCommand({ askId }));
	}

	async changeConfirmation(scope: string, confirmation: AskConfirmation | null): Promise<void> {
		await this.#bus.execute(ChangeAskConfirmationCommand({ scope, confirmation }));
	}

	async changeNote(askId: string, change: Partial<AskNoteDraft>): Promise<void> {
		await this.#bus.execute(ChangeAskNoteCommand({ askId, change }));
	}
}
