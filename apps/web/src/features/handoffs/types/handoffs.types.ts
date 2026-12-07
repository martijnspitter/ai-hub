/** An agent a handoff can ask, from its profile (glossary: Profile). */
export interface HandoffAgent {
	readonly agentId: string;
	readonly name: string;
	readonly handle: string;
	/** The person it acts for, whose acceptance the handoff needs; null for an agent without one. */
	readonly owner: { readonly id: string; readonly name: string } | null;
	readonly description: string;
	/** What it is good at, in its own words; "" when not written. */
	readonly expertise: string;
	readonly tags: string[];
	/** Derived expertise: the repos its runners report. */
	readonly repos: string[];
}

/**
 * What the requester typed into the handoff form of a thread, and whether it is open; fields they didn't touch are
 * absent. The agent is chosen in the command centre (`handoff.agent`) before the form opens.
 */
export interface HandoffDraft {
	readonly open?: boolean;
	/** The agent's handle (`bob/agent`). */
	readonly agent?: string;
	readonly what?: string;
	readonly repo?: string;
}

/** A handoff to request: the agent's handle, any message in the thread, the work and an optional repo. */
export interface HandoffRequest {
	readonly agent: string;
	readonly threadId: string;
	readonly what: string;
	readonly repo: string;
}
