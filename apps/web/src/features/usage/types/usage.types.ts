/** What a set of turns used (`get_usage`): numbers only. A cost nobody reported is missing, never zero. */
export interface UsageTotals {
	readonly turns: number;
	readonly inputTokens: number;
	readonly outputTokens: number;
	readonly cacheReadTokens: number;
	readonly cacheWriteTokens: number;
	/** The sum of the costs the harness reported, in US dollars. */
	readonly costUsd: number;
	/** Turns whose harness reported no cost: `costUsd` doesn't include them. */
	readonly turnsWithoutCost: number;
}

export interface UsageDay extends UsageTotals {
	/** The UTC day, `2026-12-05`. */
	readonly day: string;
}

export interface UsageSession extends UsageTotals {
	readonly sessionId: string;
	readonly threadId: string;
	readonly harness: string;
}

export interface UsageSwarm extends UsageTotals {
	readonly swarmId: string;
}

/** Your agent's usage over a window (the last seven days unless asked otherwise). */
export interface Usage {
	readonly since: string;
	readonly until: string;
	readonly total: UsageTotals;
	readonly byDay: UsageDay[];
	readonly bySession: UsageSession[];
	readonly bySwarm: UsageSwarm[];
}

/** A figure as the views show it. */
export interface UsageTotalsViewModel {
	/** "81k in · 6.4k out"; "No usage reported" for no turn. */
	readonly tokens: string;
	/** "120k cache read · 9k cache write"; empty when there is none. */
	readonly cache: string;
	/** "$0.42", "$0.42 + 2 without cost" or "no cost reported": never $0 for an unreported cost. */
	readonly cost: string;
	/** "3 turns". */
	readonly turns: string;
}

export interface UsageDayViewModel extends UsageTotalsViewModel {
	readonly day: string;
	/** "Today", "Yesterday" or "Dec 3". */
	readonly label: string;
}
