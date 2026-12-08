import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ListChannelsCommand } from "@/features/channels";
import { ChangeAskConfirmationCommand } from "../commands/change-ask-confirmation.command";
import { ChangeAskNoteCommand } from "../commands/change-ask-note.command";
import { ListInboxCommand } from "../commands/list-inbox.command";
import type { AskConfirmation, AskNoteDraft } from "../types/inbox.types";

export interface IInboxService {
	load(): Promise<CommandResult<void>>;
	/** Reads the inbox and the channels together: an item's thread is in a channel only once its name is known (`/threads/<id>`). */
	loadWithChannels(): Promise<CommandResult<void>>;
	/** An answer that can't be undone waits for its confirmation in a view scope; null when none does any more. */
	changeConfirmation(scope: string, confirmation: AskConfirmation | null): Promise<void>;
	/** The note typed for an ask's answer (#406): a draft, sent with the answer. */
	changeNote(askId: string, change: Partial<AskNoteDraft>): Promise<void>;
}

export const InboxServiceToken = createToken<IInboxService>("InboxService");

export class InboxService implements IInboxService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	load(): Promise<CommandResult<void>> {
		return this.#bus.execute(ListInboxCommand());
	}

	async loadWithChannels(): Promise<CommandResult<void>> {
		const [inbox, channels] = await Promise.all([
			this.#bus.execute(ListInboxCommand()),
			this.#bus.execute(ListChannelsCommand()),
		]);
		return inbox.ok ? channels : inbox;
	}

	async changeConfirmation(scope: string, confirmation: AskConfirmation | null): Promise<void> {
		await this.#bus.execute(ChangeAskConfirmationCommand({ scope, confirmation }));
	}

	async changeNote(askId: string, change: Partial<AskNoteDraft>): Promise<void> {
		await this.#bus.execute(ChangeAskNoteCommand({ askId, change }));
	}
}
