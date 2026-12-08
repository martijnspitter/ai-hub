import { defineReadCommand } from "@/core/commands/read-command";
import type { IInboxAdapter } from "../adapters/inbox.adapter";
import { inboxLoaded } from "../store/inbox.slice";

/** operationId `list_inbox`: seeds the inbox; `inbox.*` events keep it live. */
export const ListInboxCommand = defineReadCommand({
	type: "list_inbox",
	read: (a: IInboxAdapter) => a.listInbox(),
	store: inboxLoaded,
});
