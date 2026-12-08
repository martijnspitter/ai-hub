import { defineReadCommand } from "@/core/commands/read-command";
import type { ISwarmsAdapter } from "../adapters/swarms.adapter";
import { swarmSettingsLoaded } from "../store/swarms.slice";

/** operationId `get_swarm_settings`. */
export const GetSwarmSettingsCommand = defineReadCommand({
	type: "get_swarm_settings",
	read: (a: ISwarmsAdapter) => a.getSettings(),
	store: swarmSettingsLoaded,
	returns: true,
});
