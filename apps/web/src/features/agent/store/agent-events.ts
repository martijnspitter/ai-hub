import type { Presence, SessionState } from "../types/agent.types";

export const RUNNER_REGISTERED = "runner.registered";
export const RUNNER_PRESENCE_CHANGED = "runner.presence_changed";
export const RUNNER_INVENTORY_REPORTED = "runner.inventory_reported";
export const RUNNER_REVOKED = "runner.revoked";
export const THREAD_SESSION_STARTED = "thread_session.started";
export const THREAD_SESSION_HELD = "thread_session.held";
export const THREAD_SESSION_RELEASED = "thread_session.released";
export const WAKE_GRANT_CREATED = "wake.grant_created";
export const WAKE_GRANT_REVOKED = "wake.grant_revoked";

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const agentEventTypes = [
	RUNNER_REGISTERED,
	RUNNER_PRESENCE_CHANGED,
	RUNNER_INVENTORY_REPORTED,
	RUNNER_REVOKED,
	THREAD_SESSION_STARTED,
	THREAD_SESSION_HELD,
	THREAD_SESSION_RELEASED,
	WAKE_GRANT_CREATED,
	WAKE_GRANT_REVOKED,
] as const;

export interface RunnerRegisteredPayload {
	readonly runner_id: string;
	readonly agent_id: string;
	readonly name: string;
}

export interface RunnerPresenceChangedPayload {
	readonly runner_id: string;
	readonly agent_id: string;
	readonly presence: Presence;
}

export interface RunnerInventoryReportedPayload {
	readonly runner_id: string;
	readonly harnesses: readonly string[];
	readonly repos: readonly string[];
	/** Absent before #152: none. */
	readonly isolation?: "none" | "nono" | "srt";
	readonly isolation_version?: string;
}

export interface RunnerRevokedPayload {
	readonly runner_id: string;
}

export interface ThreadSessionStartedPayload {
	readonly session_id: string;
	readonly agent_id: string;
	readonly thread_id: string;
	readonly harness: string;
	readonly mode: "talk" | "work";
	readonly holder: string;
	readonly held_until: string;
	readonly repo?: string;
	readonly runner_id?: string;
}

export interface ThreadSessionHeldPayload {
	readonly session_id: string;
	readonly holder: string;
	readonly held_until: string;
	readonly state: SessionState;
	/** Why the holder reports this state (#184); already redacted by the hub. */
	readonly note?: string;
}

export interface ThreadSessionReleasedPayload {
	readonly session_id: string;
	readonly state: SessionState;
}

/** Only the owner receives these (scope `owner:<id>`). */
export interface WakeGrantCreatedPayload {
	readonly grant_id: string;
	readonly agent_id: string;
}

export interface WakeGrantRevokedPayload {
	readonly grant_id: string;
}
