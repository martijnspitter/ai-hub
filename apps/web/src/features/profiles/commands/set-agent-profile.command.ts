import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IProfilesAdapter } from "../adapters/profiles.adapter";
import type { ProfileChange } from "../types/profiles.types";

/**
 * operationId `set_agent_profile` (owner-only). The profile changes in the store when `agent.profile_updated` arrives
 * on the event stream, never from here.
 */
export const SetAgentProfileCommand = defineCommand<{ change: ProfileChange }, void>(
	"set_agent_profile",
	"remote",
);

export function createSetAgentProfileHandler(
	adapter: IProfilesAdapter,
): CommandHandler<ReturnType<typeof SetAgentProfileCommand>> {
	return async (command) => {
		await adapter.setAgentProfile(command.payload.change, idempotencyKeyOf(command));
	};
}
