import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { AnswerAskCommand } from "../commands/answer-ask.command";
import { CompleteInboxItemCommand } from "../commands/complete-inbox-item.command";
import { ListInboxCommand } from "../commands/list-inbox.command";

export interface IInboxService {
	load(): Promise<CommandResult<void>>;
	/** Marks items done; done items stay done, so completing one twice is harmless. */
	complete(itemIds: readonly string[]): Promise<void>;
	/**
	 * Answers an ask: approve, deny, approve_talk or one of a choice's options. From an inbox item (its id), or from
	 * an approval card in a chat (#90, null).
	 */
	answer(itemId: string | null, askId: string, answer: string): Promise<CommandResult<void>>;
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

	answer(itemId: string | null, askId: string, answer: string): Promise<CommandResult<void>> {
		return this.#bus.execute(AnswerAskCommand({ itemId, askId, answer }));
	}

	async complete(itemIds: readonly string[]): Promise<void> {
		await Promise.all(
			itemIds.map((itemId) => this.#bus.execute(CompleteInboxItemCommand({ itemId }))),
		);
	}
}
