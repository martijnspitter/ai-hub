import { defineReadCommand } from "@/core/commands/read-command";
import type { IOrgAdapter } from "../adapters/org.adapter";
import { orgSettingsLoaded } from "../store/org.slice";

/** operationId `get_org_settings` (admins, person token): the Org's name and allow-list, with where each comes from. */
export const GetOrgSettingsCommand = defineReadCommand({
	type: "get_org_settings",
	read: (a: IOrgAdapter) => a.getSettings(),
	store: orgSettingsLoaded,
});
