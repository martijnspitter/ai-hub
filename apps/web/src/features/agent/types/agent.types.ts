import type { components } from "@/shared/api/schema.gen";

/** `working`: a runner runs a turn. `idle`: a runner is connected. `offline`: none is (ADR-0006). */
export type Presence = components["schemas"]["RunnerPresence"];

/** An agent's presence through its runners (`get_agent_presence`). */
export interface AgentPresence {
	readonly agentId: string;
	readonly presence: Presence;
	readonly since: string | null;
}

/** A machine that runs your agent's sessions (`list_runners`, `runner.*` events). */
export interface Runner {
	readonly id: string;
	readonly name: string;
	readonly presence: Presence;
	readonly presenceChangedAt: string;
	readonly harnesses: string[];
	readonly repos: string[];
}

export type SessionState = components["schemas"]["ThreadSessionState"];

/** A harness session bound to a thread for your agent (`list_thread_sessions`, `thread_session.*` events). */
export interface AgentSession {
	readonly id: string;
	readonly threadId: string;
	readonly harness: string;
	readonly mode: components["schemas"]["WakeMode"];
	readonly state: SessionState;
	readonly holder: string | null;
	readonly heldUntil: string | null;
	/** The repo it works in, a normalised remote (`github.com/acme/web-app`); null when it was started without one. */
	readonly repo: string | null;
	readonly createdAt: string;
	readonly updatedAt: string;
}
