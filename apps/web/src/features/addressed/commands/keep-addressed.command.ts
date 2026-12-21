import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IAddressedStorageAdapter } from "../adapters/addressed-storage.adapter";
import type { AddressedChange } from "../store/addressed.slice";

/** Local command: keeps who a conversation's messages are for for the tab, so a reload brings the chip back. */
export const KeepAddressedCommand = defineCommand<AddressedChange, void>("keep_addressed", "local");

export function createKeepAddressedHandler(
	storage: IAddressedStorageAdapter,
): CommandHandler<ReturnType<typeof KeepAddressedCommand>> {
	return (command) => {
		storage.save(command.payload.conversationId, command.payload.handles);
	};
}
