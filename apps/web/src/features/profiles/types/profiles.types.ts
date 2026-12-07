/** An agent's profile as everyone sees it (glossary: Profile). */
export interface AgentProfile {
	readonly agentId: string;
	/** What the agent is shown as: the name its owner gave it, else the derived "Anna's agent" (#402). */
	readonly name: string;
	/** The name its owner gave it; "" while the name is derived. */
	readonly customName: string;
	readonly handle: string;
	/** Personal agents: the person it acts for. */
	readonly onBehalfOf: {
		readonly id: string;
		readonly name: string;
		readonly handle: string;
	} | null;
	readonly description: string;
	readonly expertise: string;
	readonly tags: string[];
	/** Derived expertise: the repos its runners report. */
	readonly repos: string[];
	/** The repo its owner prefers its new threads to work in (the cascade's last step); "" when none. */
	readonly preferredRepo: string;
}

/** What the owner has typed into the profile form; fields they didn't touch are absent. */
export interface ProfileDraft {
	/** The agent's own name; "" is the derived one. */
	readonly name?: string;
	/** Why the last save was refused (`name_taken`, with the hub's hint), shown at the field; null once it is typed again. */
	readonly problem?: { readonly code: string; readonly hint: string } | null;
	readonly description?: string;
	readonly expertise?: string;
	/** Comma-separated, as typed. */
	readonly tags?: string;
	readonly preferredRepo?: string;
}

/** What the owner saves: the fields that changed. */
export interface ProfileChange {
	/** The agent's own name; "" returns to the derived name. */
	readonly name?: string;
	readonly description?: string;
	readonly expertise?: string;
	readonly tags?: readonly string[];
	/** "" clears it. */
	readonly preferredRepo?: string;
}

/** What the agents directory is narrowed to (`?expertise=` and `?repo=`); empty means no narrowing. */
export interface AgentFilter {
	readonly expertise: string;
	readonly repo: string;
}
