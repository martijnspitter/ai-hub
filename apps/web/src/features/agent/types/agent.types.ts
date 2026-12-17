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
	/** The org repos it can work in (#603): the ones it has and every one it clones at the first wake. */
	readonly canServe: string[];
	/** The disk its own clones use, in bytes (#603). */
	readonly managedClonesBytes: number;
	/** The sandbox it wraps sessions in (#152), with its version; `none` when it runs without. */
	readonly isolation: { readonly name: "none" | "nono" | "srt"; readonly version: string };
	/** The owner's setting (#572): keep this computer awake while the daemon runs a turn. Off by default. */
	readonly keepAwake: boolean;
	/** The daemon holds an idle-sleep assertion now; going offline releases it. */
	readonly keepingAwake: boolean;
	/** The viewers its daemon can open a session's live view in (#706): \`rex\`. Empty without one, or before #706. */
	readonly canOpenViews: string[];
	/** The \`hub\` version its daemon runs (\`setup.version\`, #813); empty until the daemon says it. */
	readonly version: string;
	/** The hub's verdict on its setup (\`health.ok\`): every check passes. The hub decides, the client only draws it. */
	readonly healthy: boolean;
	/** The checks behind the verdict, \`versions\` first, as the hub worded them. Empty until the hub says it. */
	readonly checks: RunnerCheck[];
	/** When it last used one of its tokens; null if never. Says when an offline machine was last there. */
	readonly lastSeenAt: string | null;
}

/** One check of a runner's setup, as the hub judged it (\`Runner.health.checks\`). */
type RunnerCheck = components["schemas"]["RunnerHealthCheck"];

export type SessionState = components["schemas"]["ThreadSessionState"];

/** A harness session bound to a thread for your agent (`list_thread_sessions`, `thread_session.*` events). */
export interface AgentSession {
	readonly id: string;
	/** The agent the session belongs to (`ag_…`): yours, as the hub lists only your agent's. */
	readonly agentId: string;
	/** The runner that started it, whose machine holds the harness session; null when started with another token. */
	readonly runnerId: string | null;
	readonly threadId: string;
	readonly harness: string;
	readonly mode: components["schemas"]["WakeMode"];
	readonly state: SessionState;
	readonly holder: string | null;
	readonly heldUntil: string | null;
	/** The repo it works in, a normalised remote (`github.com/acme/web-app`); null when it was started without one. */
	readonly repo: string | null;
	/** Why it waits, as its holder reported it (the commands a work turn was denied, #184); the hub redacted it. */
	readonly note: string | null;
	/** #608: person-triggered turns in which the agent acted before saying what it would do, and the last tool. The fact only. */
	readonly actedBeforeSaying: { readonly turns: number; readonly tool: string | null } | null;
	readonly createdAt: string;
	readonly updatedAt: string;
}

/**
 * A thread grant (#156): you approved a wake-up for its thread, so the same sender's follow-ups there wake your agent
 * without a new ask until it expires (`list_wake_grants`, `wake.grant_*` events). Only you see them.
 */
export interface WakeGrant {
	readonly id: string;
	readonly threadId: string;
	readonly sender: { readonly id: string; readonly handle: string; readonly displayName: string };
	readonly createdAt: string;
	readonly expiresAt: string;
}

/** "Acted before saying what it would do": the note's words, and the tool as its hover text. The fact only (ADR-0012). */
export interface ActedNote {
	readonly text: string;
	readonly title: string | null;
}
