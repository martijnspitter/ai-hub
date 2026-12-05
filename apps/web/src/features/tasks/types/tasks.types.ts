export type TaskState = "open" | "claimed" | "held" | "done" | "failed" | "cancelled";

/** A task (ADR-0010): a thread with state that an agent claims with a lease. */
export interface Task {
	readonly id: string;
	readonly threadId: string;
	readonly channel: string;
	readonly title: string;
	readonly state: TaskState;
	/** Open, and every task it depends on is done. */
	readonly ready: boolean;
	readonly dependsOn: string[];
	/** The agent holding the claim, and when its lease ends. */
	readonly claimedBy: string | null;
	readonly leaseExpiresAt: string | null;
	/** Who it is meant for. */
	readonly assignee: string | null;
	readonly result: string | null;
}

/** Which tasks to read: a channel's, or the task of one thread. */
export interface TaskFilter {
	readonly channel?: string;
	readonly threadId?: string;
}

/** A task as the views show it. */
export interface TaskViewModel {
	readonly id: string;
	readonly title: string;
	/** "open · ready", "claimed by Bob's agent", "done", … */
	readonly status: string;
	readonly tone: "neutral" | "accent" | "success" | "warning" | "danger";
	/** "depends on 2 tasks", or null. */
	readonly dependencies: string | null;
	/** "meant for Bob's agent", or null. */
	readonly assignee: string | null;
	/** The completion note or the reason it failed, or null. */
	readonly result: string | null;
	readonly threadId: string;
	readonly channel: string;
}
