// What a machine (a runner of your agent) looks like on screen (#813): one row, and the check lines under it. The same
// row and lines are drawn on /agent, in Settings → My agent and, for the checks, on Get started. The hub decides every
// ✓ and ✗ (ADR-0018): this only words it.

/** A runner's presence: `working` runs a turn, `idle` is connected, `offline` is not (ADR-0006). */
export type MachinePresence = "working" | "idle" | "offline";

/** One check of a machine's setup, as the hub judged it: ✓ or ✗, what was found, and the command that fixes a ✗. */
export interface MachineCheck {
	/** `versions`, `harness`, `skill`, `daemon`; an open set, a newer daemon may report checks this app doesn't know. */
	readonly key: string;
	readonly ok: boolean;
	/** What was found, in the hub's words ("hub 0.3.5 is older than this hub (0.4.0)"). */
	readonly detail: string | null;
	/** The command that fixes a failing check, copyable. */
	readonly fix: string | null;
}

/** What a row needs to know of a runner; the agent feature's `Runner` has it. */
export interface MachineSource {
	readonly id: string;
	readonly name: string;
	readonly presence: MachinePresence;
	readonly presenceChangedAt: string;
	readonly harnesses: readonly string[];
	readonly repos: readonly string[];
	/** The sandbox it wraps sessions in, with its version; `none` when it runs without. */
	readonly isolation: { readonly name: string; readonly version: string };
	readonly keepAwake: boolean;
	readonly keepingAwake: boolean;
	/** When it last used one of its tokens; null if never. Absent where the hub doesn't say it. */
	readonly lastSeenAt?: string | null;
	/** The daemon's `hub` version; null or empty until the daemon says it. */
	readonly version?: string | null;
	/** The hub's verdict per check, `versions` first; empty or absent until the hub says it. */
	readonly checks?: readonly MachineCheck[];
	/** The hub's verdict on the whole setup: every check passes. */
	readonly healthy?: boolean;
}

/** A ✓ or ✗ with its words. */
export interface FactViewModel {
	readonly key: string;
	readonly label: string;
	readonly ok: boolean;
	/** "Daemon is running: passing", for screen readers (the ✓ or ✗ is only a picture). */
	readonly srLabel: string;
}

/** A check: its ✓ or ✗, what was found and, for a ✗, the command that fixes it. */
export interface CheckViewModel extends FactViewModel {
	readonly detail: string | null;
	readonly fix: string | null;
}

export type MachineTone = "accent" | "success" | "neutral";

/** One machine's row. */
export interface MachineRowViewModel {
	readonly id: string;
	readonly name: string;
	readonly presence: string;
	readonly tone: MachineTone;
	/** "since 10:00" while it is there, "last seen 10:00" (or "never seen") while it is not. */
	readonly seen: string;
	readonly harnesses: string;
	/** "nono 0.83.0", or "no isolation". */
	readonly isolation: string;
	readonly repos: readonly string[];
	/** "hub 0.4.0", or null while the hub doesn't say. */
	readonly version: string | null;
	/** The setup checks, ✓ and ✗, the row lists while any fails; empty while the hub doesn't say (then it shows none). */
	readonly checks: readonly CheckViewModel[];
	/** One quiet line ("All checks pass") instead of the list when the hub says every check passes; else null. */
	readonly allPass: FactViewModel | null;
	/** The owner's keep-awake setting, as the switch shows it. */
	readonly keepAwake: boolean;
	/** The daemon is keeping the computer awake now. */
	readonly keepingAwake: boolean;
}

/** How a list of machines stands: still loading, failed (retry), or ready. */
export type MachineListStatus = "loading" | "failed" | "ready";
