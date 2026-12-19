import { CommandBusToken } from "@/core/commands/command-bus";
import { defineFeature } from "@/core/di/feature";
import {
	AddressedStorageAdapterToken,
	createAddressedStorageAdapter,
} from "./adapters/addressed-storage.adapter";
import {
	ChangeAddressedCommand,
	changeAddressedHandler,
} from "./commands/change-addressed.command";
import {
	createKeepAddressedHandler,
	KeepAddressedCommand,
} from "./commands/keep-addressed.command";
import {
	createRestoreAddressedHandler,
	RestoreAddressedCommand,
} from "./commands/restore-addressed.command";
import { AddressedService, AddressedServiceToken } from "./services/addressed.service";
import { addressedReducer } from "./store/addressed.slice";
import { addressedSettlers } from "./store/addressed-settlers";

/**
 * Who a direct conversation's messages are for (#833): a conversation opened through someone's agent writes "For Anna's
 * agent" above its composer and every message wakes that agent, until the chip is removed.
 */
export const addressedFeature = defineFeature({
	name: "addressed",
	reducers: { addressed: addressedReducer },
	settlers: addressedSettlers,
	register: ({ container, bus }) => {
		container
			.register(AddressedStorageAdapterToken, () => createAddressedStorageAdapter())
			.register(AddressedServiceToken, (c) => new AddressedService(c.resolve(CommandBusToken)));
		const storage = container.resolve(AddressedStorageAdapterToken);
		bus
			.register(RestoreAddressedCommand, createRestoreAddressedHandler(storage))
			.register(ChangeAddressedCommand, changeAddressedHandler)
			.register(KeepAddressedCommand, createKeepAddressedHandler(storage));
	},
});
