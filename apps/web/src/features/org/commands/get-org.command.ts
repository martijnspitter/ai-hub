import { defineReadCommand } from "@/core/commands/read-command";
import type { IOrgAdapter } from "../adapters/org.adapter";
import { orgNameLoaded } from "../store/org.slice";

/** operationId `get_org` (public): the Org's name, for the login page, the sidebar and Settings. */
export const GetOrgCommand = defineReadCommand({
	type: "get_org",
	read: (a: IOrgAdapter) => a.getOrgName(),
	store: orgNameLoaded,
});
