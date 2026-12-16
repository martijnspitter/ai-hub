import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ListChannelsCommand } from "@/features/channels";
import { ListInboxCommand } from "../commands/list-inbox.command";

export interface IInboxService {
	load(): Promise<CommandResult<void>>;
	/** Reads the inbox and the channels together: an item's thread is in a channel only once its name is known (`/threads/<id>`). */
	loadWithChannels(): Promise<CommandResult<void>>;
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
}
