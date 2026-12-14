import { defineReadCommand } from "@/core/commands/read-command";
import type { IHubCommandsAdapter } from "../adapters/hub-commands.adapter";
import { hubExtensionsLoaded } from "../store/hub-commands.slice";

/** operationId `list_hub_extensions` (admins): the hub's extensions with their switches, what Settings → Hub → Commands lists. */
export const ListHubExtensionsCommand = defineReadCommand({
	type: "list_hub_extensions",
	read: (a: IHubCommandsAdapter) => a.listHubExtensions(),
	store: hubExtensionsLoaded,
});
