import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IInboxAdapter } from "../adapters/inbox.adapter";
import { inboxLoaded } from "../store/inbox.slice";

/** operationId `list_inbox`: seeds the inbox; `inbox.*` events keep it live. */
export const ListInboxCommand = defineCommand<void, void>("list_inbox", "remote");

export function createListInboxHandler(
	adapter: IInboxAdapter,
): CommandHandler<ReturnType<typeof ListInboxCommand>> {
	return async (_command, { dispatch }) => {
		dispatch(inboxLoaded(await adapter.listInbox()));
	};
}
