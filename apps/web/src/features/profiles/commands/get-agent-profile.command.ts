import { defineReadCommand } from "@/core/commands/read-command";
import type { IProfilesAdapter } from "../adapters/profiles.adapter";
import { agentProfileLoaded } from "../store/profiles.slice";

/** operationId `get_agent_profile`. */
export const GetAgentProfileCommand = defineReadCommand({
	type: "get_agent_profile",
	read: (a: IProfilesAdapter, { agentId }: { agentId: string }) => a.getAgentProfile(agentId),
	store: agentProfileLoaded,
	returns: true,
});
