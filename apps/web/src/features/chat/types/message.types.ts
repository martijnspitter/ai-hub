import type { CardViewModel } from "./card.types";

/** A message as the views show it, with provenance like `hub read`: author (@handle) · harness · repo · label · time. */
export interface MessageViewModel {
	readonly id: string;
	/** Who wrote it; an agent with the person it acts for, e.g. "Anna's agent · on behalf of Anna" (ADR-0027). */
	readonly author: string;
	readonly handle: string;
	readonly isAgent: boolean;
	/** Harness and session label, e.g. "claude-code · #13 agent CLI"; empty for messages without provenance. */
	readonly provenance: string;
	readonly time: string;
	/** It continues the message before it (same author, minutes apart): it shares that message's header (#159). */
	readonly continued: boolean;
	/** "edited 10:40" once the message was edited (#87); otherwise null. */
	readonly edited: string | null;
	readonly body: string;
	/** The cards this client draws, below the body; others are left out (the body stands for them). */
	readonly cards: readonly CardViewModel[];
	/** For a deleted message, its tombstone instead of a body and cards: "Message deleted by Bob · …"; otherwise null. */
	readonly deleted: string | null;
}

/** A message on its way, or one the hub refused (with its problem: what went wrong and how to fix it). */
export interface PendingMessageViewModel {
	readonly clientId: string;
	readonly author: string;
	readonly handle: string;
	readonly body: string;
	readonly failed: boolean;
	/** "Sending…", or the problem in words. */
	readonly status: string;
	readonly code: string | null;
	readonly hint: string | null;
}
