export const RUNNER_REGISTERED = "runner.registered";
export const RUNNER_PRESENCE_CHANGED = "runner.presence_changed";
export const RUNNER_INVENTORY_REPORTED = "runner.inventory_reported";
export const RUNNER_REVOKED = "runner.revoked";
export const RUNNER_KEEP_AWAKE_SET = "runner.keep_awake_set";
export const RUNNER_KEEPING_AWAKE_CHANGED = "runner.keeping_awake_changed";
export const THREAD_SESSION_STARTED = "thread_session.started";
export const THREAD_SESSION_HELD = "thread_session.held";
export const THREAD_SESSION_RELEASED = "thread_session.released";
export const THREAD_SESSION_ACTED_BEFORE_SAYING = "thread_session.acted_before_saying";
export const WAKE_GRANT_CREATED = "wake.grant_created";
export const WAKE_GRANT_REVOKED = "wake.grant_revoked";

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const agentEventTypes = [
	RUNNER_REGISTERED,
	RUNNER_PRESENCE_CHANGED,
	RUNNER_INVENTORY_REPORTED,
	RUNNER_REVOKED,
	RUNNER_KEEP_AWAKE_SET,
	RUNNER_KEEPING_AWAKE_CHANGED,
	// Not projected by this feature: core/store/notices.slice.ts shows the daemon's answer as a notice (#706).
	"runner.view_answered",
	THREAD_SESSION_STARTED,
	THREAD_SESSION_HELD,
	THREAD_SESSION_RELEASED,
	THREAD_SESSION_ACTED_BEFORE_SAYING,
	WAKE_GRANT_CREATED,
	WAKE_GRANT_REVOKED,
] as const;
