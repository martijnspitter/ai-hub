/** An agent's profile as everyone sees it (glossary: Profile). */
export interface AgentProfile {
	readonly agentId: string;
	readonly name: string;
	readonly handle: string;
	/** Personal agents: the person it acts for. */
	readonly onBehalfOf: { readonly name: string; readonly handle: string } | null;
	readonly description: string;
	readonly expertise: string;
	readonly tags: string[];
	/** Derived expertise: the repos its runners report. */
	readonly repos: string[];
}

/** What the owner has typed into the profile form; fields they didn't touch are absent. */
export interface ProfileDraft {
	readonly description?: string;
	readonly expertise?: string;
	/** Comma-separated, as typed. */
	readonly tags?: string;
}

/** What the owner saves: the fields that changed. */
export interface ProfileChange {
	readonly description?: string;
	readonly expertise?: string;
	readonly tags?: readonly string[];
}

/** What the agents directory is narrowed to (`?expertise=` and `?repo=`); empty means no narrowing. */
export interface AgentFilter {
	readonly expertise: string;
	readonly repo: string;
}
