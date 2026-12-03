import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IProfilesAdapter } from "../adapters/profiles.adapter";
import { agentProfileLoaded } from "../store/profiles.slice";
import type { AgentProfile } from "../types/profiles.types";

/** operationId `get_agent_profile`. */
export const GetAgentProfileCommand = defineCommand<{ agentId: string }, AgentProfile>(
	"get_agent_profile",
	"remote",
);

export function createGetAgentProfileHandler(
	adapter: IProfilesAdapter,
): CommandHandler<ReturnType<typeof GetAgentProfileCommand>> {
	return async (command, { dispatch }) => {
		const profile = await adapter.getAgentProfile(command.payload.agentId);
		dispatch(agentProfileLoaded(profile));
		return profile;
	};
}
