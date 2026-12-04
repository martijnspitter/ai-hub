import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { ISwarmsAdapter } from "../adapters/swarms.adapter";
import { swarmChannelLoaded } from "../store/swarms.slice";
import type { SwarmChannel } from "../types/swarms.types";

/** operationId `get_swarm`: the swarm and the threads of its channel (`get_thread` for each sub-agent's). */
export const GetSwarmCommand = defineCommand<{ swarmId: string }, SwarmChannel>(
	"get_swarm",
	"remote",
);

export function createGetSwarmHandler(
	adapter: ISwarmsAdapter,
): CommandHandler<ReturnType<typeof GetSwarmCommand>> {
	return async (command, { dispatch }) => {
		const channel = await adapter.getSwarmChannel(command.payload.swarmId);
		dispatch(swarmChannelLoaded(channel));
		return channel;
	};
}
