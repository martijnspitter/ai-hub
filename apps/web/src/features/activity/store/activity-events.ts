/** An agent's activity in a thread changed (#279); the hub says it with the thread's own scope. */
export const THREAD_AGENT_ACTIVITY_CHANGED = "thread.agent_activity_changed";

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const activityEventTypes = [THREAD_AGENT_ACTIVITY_CHANGED] as const;
