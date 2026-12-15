import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeScheduleDraftCommand } from "../commands/change-schedule-draft.command";
import { ListScheduledMessagesCommand } from "../commands/list-scheduled-messages.command";
import type { ScheduleDraft } from "../types/scheduled-message.types";

export interface IScheduledMessagesService {
	/** Reads your pending messages (`list_scheduled_messages`). */
	loadScheduled(): Promise<CommandResult<void>>;
	/** A time picker opened or closed, or what is chosen or typed in it changed. */
	changeDraft(scope: string, change: Partial<ScheduleDraft>): Promise<void>;
}

export const ScheduledMessagesServiceToken = createToken<IScheduledMessagesService>(
	"ScheduledMessagesService",
);

export class ScheduledMessagesService implements IScheduledMessagesService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadScheduled(): Promise<CommandResult<void>> {
		return this.#bus.execute(ListScheduledMessagesCommand());
	}

	async changeDraft(scope: string, change: Partial<ScheduleDraft>): Promise<void> {
		await this.#bus.execute(ChangeScheduleDraftCommand({ scope, change }));
	}
}
