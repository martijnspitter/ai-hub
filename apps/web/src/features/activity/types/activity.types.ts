/** What an agent is doing in a thread (`get_thread_activity`, #279). Idle agents aren't kept. */
export type ActivityState =
	| "queued"
	| "needs_approval"
	| "starting"
	| "working"
	| "waiting"
	| "failed";

export interface AgentActivity {
	readonly agentId: string;
	readonly handle: string;
	readonly name: string;
	/** The person the agent acts for, when the hub said. */
	readonly ownerName: string | null;
	readonly state: ActivityState;
	/** With `queued`: none of the agent's runners was connected. */
	readonly runnerOffline: boolean;
	/** With `needs_approval`: the wake ask the owner answers. */
	readonly askId: string | null;
	/** When the state began (RFC 3339). */
	readonly since: string;
}

/** What the hub knows now about a thread, as `get_thread_activity` says. */
export interface ThreadActivitySnapshot {
	readonly threadId: string;
	readonly agents: readonly AgentActivity[];
}

/**
 * One line under the last message: an agent that will answer, or is answering. `plain` lines are one sentence; a
 * `working` line has a rotating verb between `before` and `after` (the view animates it; `text` is what reduced
 * motion shows instead); a `failed` line offers to try again.
 */
export interface IndicatorLineViewModel {
	readonly id: string;
	readonly kind: "plain" | "working" | "failed";
	readonly text: string;
	/** Smaller, after the sentence: "Its runner is offline". */
	readonly note: string | null;
	readonly before: string;
	readonly after: string;
	/** Already translated and shuffled for this turn. */
	readonly verbs: readonly string[];
	/** When the turn began; the view shows how long it has been going. */
	readonly since: string;
	readonly formatElapsed: (seconds: number) => string;
	/** The agent's handle, for "Try again". */
	readonly handle: string;
	readonly tryAgainLabel: string;
}

export interface ActivityIndicatorViewModel {
	readonly lines: readonly IndicatorLineViewModel[];
	/** "+2 more" when more than three agents are at it. */
	readonly more: string | null;
}
