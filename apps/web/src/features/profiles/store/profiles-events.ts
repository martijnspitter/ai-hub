export const AGENT_PROFILE_UPDATED = "agent.profile_updated";

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const profilesEventTypes = [AGENT_PROFILE_UPDATED] as const;

export interface AgentProfileUpdatedPayload {
	readonly agent_id: string;
	readonly description: string;
	readonly expertise: string;
	readonly tags: string[];
	/** Absent when the agent has none (and in events from before it existed). */
	readonly preferred_repo?: string;
}
