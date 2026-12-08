import { defineReadCommand } from "@/core/commands/read-command";
import type { IChatAdapter } from "../adapters/chat.adapter";
import { peopleLoaded } from "../store/snapshots";

/** operationId `list_users`: who can be @mentioned or talked to. */
export const ListUsersCommand = defineReadCommand({
	type: "list_users",
	read: (a: IChatAdapter) => a.listUsers(),
	store: peopleLoaded,
});
