import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeAddressedCommand } from "../commands/change-addressed.command";
import { KeepAddressedCommand } from "../commands/keep-addressed.command";
import { RestoreAddressedCommand } from "../commands/restore-addressed.command";

export interface IAddressedService {
	/** A composer opened: brings back who the conversation's messages were for before a reload. */
	restore(conversationId: string): Promise<void>;
	/** The person removed a chip: these are who the messages are for now. */
	change(conversationId: string, handles: readonly string[]): Promise<void>;
	/** Keeps who the messages are for, for the tab. */
	changeKept(conversationId: string, handles: readonly string[]): Promise<void>;
}

export const AddressedServiceToken = createToken<IAddressedService>("AddressedService");

export class AddressedService implements IAddressedService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	async restore(conversationId: string): Promise<void> {
		await this.#bus.execute(RestoreAddressedCommand({ conversationId }));
	}

	async change(conversationId: string, handles: readonly string[]): Promise<void> {
		await this.#bus.execute(ChangeAddressedCommand({ conversationId, handles }));
	}

	async changeKept(conversationId: string, handles: readonly string[]): Promise<void> {
		await this.#bus.execute(KeepAddressedCommand({ conversationId, handles }));
	}
}
