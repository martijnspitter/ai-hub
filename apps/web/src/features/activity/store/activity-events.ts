/** An agent's activity in a thread changed (#279); the hub says it with the thread's own scope. */
export const THREAD_AGENT_ACTIVITY_CHANGED = "thread.agent_activity_changed";

export interface ThreadAgentActivityChangedPayload {
	readonly thread_id: string;
	readonly agent_id: string;
	readonly agent_handle: string;
	readonly agent_name: string;
	readonly owner_name?: string;
	readonly state: string;
	readonly runner_offline?: boolean;
	readonly ask_id?: string;
	readonly since: string;
	/** Omitted when nothing is queued: an event is the agent's whole state, so absent means cleared (#384). */
	readonly queued_count?: number;
	readonly queued_message_ids?: readonly string[];
}

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const activityEventTypes = [THREAD_AGENT_ACTIVITY_CHANGED] as const;
