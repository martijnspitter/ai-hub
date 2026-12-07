import type { components } from "@/shared/api/schema.gen";
import type { BadgeTone } from "@/shared/ui/badge";

export type WorkSection = components["schemas"]["WorkSection"];
export type WorkState = components["schemas"]["WorkState"];
export type WorkItemKind = components["schemas"]["WorkItemKind"];

/** Someone an item waits on, or who waits on you. */
export interface WorkActor {
	readonly id: string;
	readonly handle: string;
	readonly displayName: string;
}

/** One piece of work in progress (`get_work_status`): a session, an ask or a handoff. */
export interface WorkItem {
	readonly id: string;
	readonly kind: WorkItemKind;
	readonly section: WorkSection;
	readonly state: WorkState;
	readonly title: string;
	readonly threadId: string;
	/** The space (`spc_…`); a channel's name is `channelName`, empty for a direct conversation. */
	readonly spaceId: string;
	readonly channelName: string;
	readonly repo: string | null;
	readonly mode: components["schemas"]["WakeMode"] | null;
	readonly harness: string | null;
	readonly since: string;
	readonly who: WorkActor[];
	readonly askId: string | null;
	readonly sessionId: string | null;
	/** An open session of your agent: you may stop it (a running turn is asked to stop, #191). */
	readonly stoppable: boolean;
	/** You asked the process that runs its turn to stop, and it hasn't yet. */
	readonly stopRequested: boolean;
	/** The latest status card of the thread, as text. */
	readonly statusText: string | null;
	/** A session's note: why it waits, e.g. the commands a work turn was denied (#184); the hub redacted it. */
	readonly note: string | null;
	/** Why a session ended on its own: it sat idle with nobody to resume it (#286); null for any other end. */
	readonly endReason: components["schemas"]["ThreadSessionEndReason"] | null;
}

export type SubAgentState = components["schemas"]["SubAgentState"];

/** A sub-agent of a swarm: a session of your agent that works part of a job in its own worktree (#175). */
export interface WorkSubAgent {
	readonly number: number;
	readonly label: string;
	readonly brief: string;
	readonly state: SubAgentState;
}

/** A swarm your agent leads: its sub-agents and the swarm channel where they work. */
export interface WorkSwarm {
	readonly id: string;
	readonly title: string;
	readonly createdAt: string;
	readonly subAgents: WorkSubAgent[];
}

/** A task your agent holds a claim on (`list_tasks`, claimed). */
export interface WorkTask {
	readonly id: string;
	readonly title: string;
	readonly channel: string;
	readonly threadId: string;
	readonly claimedBy: string;
	readonly claimedAt: string;
}

/** Your unit's work in progress, grouped by section in the order the hub sends it, with its swarms and tasks. */
export interface WorkStatus {
	readonly agent: WorkActor;
	readonly items: WorkItem[];
	readonly swarms: WorkSwarm[];
	readonly tasks: WorkTask[];
}

/** Where an item's thread is: the route to open it. */
export type WorkThreadLink =
	| { readonly kind: "channel"; readonly channel: string; readonly threadId: string }
	| { readonly kind: "direct"; readonly conversationId: string; readonly threadId: string };

export interface WorkItemViewModel {
	readonly id: string;
	readonly title: string;
	readonly stateLabel: string;
	readonly tone: BadgeTone;
	/** How long it has been in this state, "for 5 min". */
	readonly elapsed: string;
	/** Who it waits on, or who waits on you; empty for none. */
	readonly who: string;
	/** Repo, mode and harness, in the order people look for them. */
	readonly details: readonly string[];
	/** The thread's latest status card, as text. */
	readonly statusText: string | null;
	/** A session's note, why it waits (#184), or null. */
	readonly note: string | null;
	/** Why it ended on its own ("Ended: it sat idle and nobody resumed it"), or null (#286). */
	readonly endNote: string | null;
	/** What happens to an idle session ("Resumes on the next message"), or null for any other (#286). */
	readonly resumeNote: string | null;
	readonly link: WorkThreadLink;
	/** What opening it is called: answering for what waits on you. */
	readonly openLabel: string;
	/** The session whose usage the row shows (#322); null for an ask or a handoff. */
	readonly usageSessionId: string | null;
	/** The session you may stop, when you may. */
	readonly stopSessionId: string | null;
	/** A session of your own agent: "Copy terminal command" (#413) with the runner's name, "" when unknown. */
	readonly copyTail: { readonly sessionId: string; readonly runnerName: string } | null;
}

export interface WorkSubAgentViewModel {
	readonly key: string;
	readonly label: string;
	readonly brief: string;
	readonly stateLabel: string;
	readonly tone: BadgeTone;
	/** The sub-agent you may stop: `swarmId` and `number`; null once it ended or is stopping. */
	readonly stop: { readonly swarmId: string; readonly number: number } | null;
}

export interface WorkSwarmViewModel {
	readonly id: string;
	readonly title: string;
	readonly elapsed: string;
	/** "2 of 3 sub-agents at work". */
	readonly summary: string;
	readonly subAgents: readonly WorkSubAgentViewModel[];
}

export interface WorkTaskViewModel {
	readonly id: string;
	readonly title: string;
	readonly elapsed: string;
	readonly channel: string;
	readonly threadId: string;
}

export interface WorkSectionViewModel {
	readonly section: WorkSection;
	readonly title: string;
	readonly empty: string;
	readonly items: readonly WorkItemViewModel[];
	/** Idle sessions, folded away by default (#286): only the agent's section has any. */
	readonly idleItems: readonly WorkItemViewModel[];
	/** "Idle (3)": the fold's summary. */
	readonly idleTitle: string;
}

/** One selectable row of the page: its id, where `enter` goes and what its own actions need (see `toListContext`). */
export interface WorkSelectable {
	readonly id: string;
	readonly openPath: string;
	readonly itemContexts: readonly string[];
	readonly itemData: Readonly<Record<string, string>>;
}

/** A stop that waits for the person's confirmation (a dialog): a session, or one sub-agent of a swarm. */
export type StopConfirmation =
	| { readonly kind: "session"; readonly sessionId: string; readonly label: string }
	| {
			readonly kind: "subAgent";
			readonly swarmId: string;
			readonly number: number;
			readonly label: string;
	  };
