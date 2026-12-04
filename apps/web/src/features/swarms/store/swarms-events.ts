export const SWARM_SETTINGS_UPDATED = "swarm.settings_updated";

/**
 * The event types that change a swarm channel: the swarm and its sub-agents, and the messages written there. Their
 * payloads name no one the views show, so any of them counts as a change and the open channel is read again.
 */
export const swarmChannelEventTypes = [
	"swarm.started",
	"swarm.sub_agent_added",
	"swarm.sub_agent_started",
	"swarm.sub_agent_stop_requested",
	"swarm.sub_agent_finished",
	"swarm.stopped",
	"message.posted",
	"message.edited",
	"message.deleted",
] as const;

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const swarmsEventTypes = [...swarmChannelEventTypes, SWARM_SETTINGS_UPDATED] as const;

export interface SwarmSettingsUpdatedPayload {
	readonly agent_id: string;
	readonly model: string;
	readonly sub_agent_model: string;
	readonly max_sub_agents: number;
}
