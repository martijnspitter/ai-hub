import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { ISwarmsAdapter } from "../adapters/swarms.adapter";
import type { SwarmSettingsChange } from "../types/swarms.types";

/**
 * operationId `set_swarm_settings` (owner-only). The settings change in the store when `swarm.settings_updated`
 * arrives on the event stream, never from here.
 */
export const SetSwarmSettingsCommand = defineCommand<{ change: SwarmSettingsChange }, void>(
	"set_swarm_settings",
	"remote",
);

export function createSetSwarmSettingsHandler(
	adapter: ISwarmsAdapter,
): CommandHandler<ReturnType<typeof SetSwarmSettingsCommand>> {
	return async (command) => {
		await adapter.setSettings(command.payload.change, idempotencyKeyOf(command));
	};
}
