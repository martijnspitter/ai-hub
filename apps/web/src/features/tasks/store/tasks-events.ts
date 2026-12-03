export const TASK_CREATED = "task.created";
export const TASK_CLAIMED = "task.claimed";
export const TASK_RENEWED = "task.renewed";
export const TASK_RELEASED = "task.released";
export const TASK_LEASE_EXPIRED = "task.lease_expired";
export const TASK_COMPLETED = "task.completed";
export const TASK_FAILED = "task.failed";
export const TASK_CANCELLED = "task.cancelled";

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const tasksEventTypes = [
	TASK_CREATED,
	TASK_CLAIMED,
	TASK_RENEWED,
	TASK_RELEASED,
	TASK_LEASE_EXPIRED,
	TASK_COMPLETED,
	TASK_FAILED,
	TASK_CANCELLED,
] as const;
