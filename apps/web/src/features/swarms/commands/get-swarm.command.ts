import { defineReadCommand } from "@/core/commands/read-command";
import type { ISwarmsAdapter } from "../adapters/swarms.adapter";
import { swarmChannelLoaded } from "../store/swarms.slice";

/** operationId `get_swarm`: the swarm and the threads of its channel (`get_thread` for each sub-agent's). */
export const GetSwarmCommand = defineReadCommand({
	type: "get_swarm",
	read: (a: ISwarmsAdapter, { swarmId }: { swarmId: string }) => a.getSwarmChannel(swarmId),
	store: swarmChannelLoaded,
	returns: true,
});
