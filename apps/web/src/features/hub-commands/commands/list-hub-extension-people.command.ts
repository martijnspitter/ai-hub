import { defineReadCommand } from "@/core/commands/read-command";
import type { IHubCommandsAdapter } from "../adapters/hub-commands.adapter";
import { hubCommandPeopleLoaded } from "../store/hub-commands.slice";

/** operationId `list_users`, read here only for the names of the admins who offered extensions. */
export const ListHubExtensionPeopleCommand = defineReadCommand({
	type: "list_hub_extension_people",
	read: (a: IHubCommandsAdapter) => a.listPeople(),
	store: hubCommandPeopleLoaded,
});
