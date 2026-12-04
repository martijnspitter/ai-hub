import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeAskConfirmationCommand } from "../commands/change-ask-confirmation.command";
import { ListInboxCommand } from "../commands/list-inbox.command";
import type { AskConfirmation } from "../types/inbox.types";

export interface IInboxService {
	load(): Promise<CommandResult<void>>;
	/** An answer that can't be undone waits for its confirmation in a view scope; null when none does any more. */
	changeConfirmation(scope: string, confirmation: AskConfirmation | null): Promise<void>;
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

	async changeConfirmation(scope: string, confirmation: AskConfirmation | null): Promise<void> {
		await this.#bus.execute(ChangeAskConfirmationCommand({ scope, confirmation }));
	}
}
