import { defineReadCommand } from "@/core/commands/read-command";
import type { IComposerAdapter } from "../adapters/composer.adapter";
import { peopleLoaded } from "../store/snapshots";

/** operationId `list_users`: who can be @mentioned or talked to. */
export const ListUsersCommand = defineReadCommand({
	type: "list_users",
	read: (a: IComposerAdapter) => a.listUsers(),
	store: peopleLoaded,
});
