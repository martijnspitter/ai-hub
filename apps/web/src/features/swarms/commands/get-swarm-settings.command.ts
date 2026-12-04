import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { ISwarmsAdapter } from "../adapters/swarms.adapter";
import { swarmSettingsLoaded } from "../store/swarms.slice";
import type { SwarmSettings } from "../types/swarms.types";

/** operationId `get_swarm_settings`. */
export const GetSwarmSettingsCommand = defineCommand<void, SwarmSettings>(
	"get_swarm_settings",
	"remote",
);

export function createGetSwarmSettingsHandler(
	adapter: ISwarmsAdapter,
): CommandHandler<ReturnType<typeof GetSwarmSettingsCommand>> {
	return async (_command, { dispatch }) => {
		const settings = await adapter.getSettings();
		dispatch(swarmSettingsLoaded(settings));
		return settings;
	};
}
