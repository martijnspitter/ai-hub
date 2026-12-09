import { defineReadCommand } from "@/core/commands/read-command";
import type { IProfilesAdapter } from "../adapters/profiles.adapter";
import { agentsKnown } from "../store/profiles.slice";

/** Reads the agents with `list_agents` for the mention names and owners of chips and suggestions (#626). */
export const ListMentionableAgentsCommand = defineReadCommand({
	type: "list_mentionable_agents",
	read: (a: IProfilesAdapter) => a.listAgents({ expertise: "", repo: "" }),
	store: agentsKnown,
});
