import type { NameChange } from "@/shared/lib/actor-names";
import { type HubEvent, isEventOfType } from "./events";

export const USER_PROFILE_UPDATED = "user.profile_updated";
export const AGENT_PROFILE_UPDATED = "agent.profile_updated";

/**
 * The rename an event announces, or null (any other event, or an agent profile change that leaves the name alone).
 * Slices that hold names project it with `renamedActor`.
 */
export function nameChangeOf(event: HubEvent): NameChange | null {
	if (isEventOfType(event, USER_PROFILE_UPDATED)) {
		const { user_id, display_name } = event.payload;
		return display_name ? { kind: "user", userId: user_id, displayName: display_name } : null;
	}
	if (isEventOfType(event, AGENT_PROFILE_UPDATED)) {
		const { agent_id, display_name, name, mention_name } = event.payload;
		return display_name
			? {
					kind: "agent",
					agentId: agent_id,
					displayName: display_name,
					customName: name ?? "",
					mentionName: mention_name ?? "",
				}
			: null;
	}
	return null;
}
