import { defineReadCommand } from "@/core/commands/read-command";
import type { IExtensionsAdapter } from "../adapters/extensions.adapter";
import { commandsLoaded } from "../store/extensions.slice";

/** operationId `list_commands`: the commands of the extensions you linked, seeding the catalog the events keep current. */
export const ListCommandsCommand = defineReadCommand({
	type: "list_commands",
	read: (a: IExtensionsAdapter) => a.listCommands(),
	store: commandsLoaded,
});
