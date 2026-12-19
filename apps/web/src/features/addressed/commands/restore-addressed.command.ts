import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IAddressedStorageAdapter } from "../adapters/addressed-storage.adapter";
import { addressedRestored } from "../store/addressed.slice";

/** Local command: a composer opened, so who its conversation's messages were for before a reload comes back. */
export const RestoreAddressedCommand = defineCommand<{ readonly conversationId: string }, void>(
	"restore_addressed",
	"local",
);

export function createRestoreAddressedHandler(
	storage: IAddressedStorageAdapter,
): CommandHandler<ReturnType<typeof RestoreAddressedCommand>> {
	return (command, { dispatch }) => {
		const { conversationId } = command.payload;
		const handles = storage.load(conversationId);
		if (handles.length > 0) {
			dispatch(addressedRestored({ conversationId, handles }));
		}
	};
}
