import type { NameChange } from "@/shared/lib/actor-names";
import type { HubEvent } from "./events";

export const USER_PROFILE_UPDATED = "user.profile_updated";
export const AGENT_PROFILE_UPDATED = "agent.profile_updated";

interface UserProfileUpdatedPayload {
	readonly user_id: string;
	readonly display_name: string;
}

interface AgentNamePayload {
	readonly agent_id: string;
	/** Only an event that changes the agent's name carries it (#402): what the agent is shown as. */
	readonly display_name?: string;
	/** The owner's own name for the agent; "" or absent: the derived name. */
	readonly name?: string;
}

/**
 * The rename an event announces, or null (any other event, or an agent profile change that leaves the name alone).
 * Slices that hold names project it with `renamedActor`.
 */
export function nameChangeOf(event: HubEvent): NameChange | null {
	if (event.type === USER_PROFILE_UPDATED) {
		const { user_id, display_name } = event.payload as unknown as UserProfileUpdatedPayload;
		return display_name ? { kind: "user", userId: user_id, displayName: display_name } : null;
	}
	if (event.type === AGENT_PROFILE_UPDATED) {
		const { agent_id, display_name, name } = event.payload as unknown as AgentNamePayload;
		return display_name
			? { kind: "agent", agentId: agent_id, displayName: display_name, customName: name ?? "" }
			: null;
	}
	return null;
}
