import type { AgentActivity } from "@/features/activity";
import type { SessionTail } from "@/features/agent";
import type { OverviewReference, ReferenceRowViewModel } from "@/features/references";
import type { BadgeTone } from "@/shared/ui/badge";
import type { IconName } from "@/shared/ui/icon";

/** Someone a thread item waits on, or who took part (an `Actor` of the API). */
export interface OverviewPerson {
	readonly id: string;
	readonly type: string;
	readonly handle: string;
	readonly name: string;
	/** For an agent, the person it acts for: it takes their unit colour, so the two read as one (ADR-0005). */
	readonly ownerId: string | null;
}

/** An open ask, or an unfinished handoff, and who it waits on. */
export interface WaitingOn {
	/** `ask` or `handoff`; a kind a newer hub adds is kept as it is. */
	readonly kind: string;
	readonly id: string;
	readonly title: string;
	/** The item's own state (`open`, `requested`, `working`…). */
	readonly state: string;
	readonly who: readonly OverviewPerson[];
	/** RFC 3339. */
	readonly since: string;
}

/** The fields the thread's agents keep current (`overview` of the response, #548) that the panel shows: the status and the goal. */
export interface OverviewFields {
	/** The status shown: what the agent said, overruled by the facts. `running`, `waiting`, `blocked`, `done`, `idle`; a value a newer hub adds is kept. */
	readonly status: string;
	readonly goal: string;
}

/** One thing the thread is about (`topics.items`, #278). `kind` and `bucket` keep a value a newer hub adds. */
export interface Topic {
	readonly kind: string;
	readonly title: string;
	readonly bucket: string;
	readonly state: string;
	readonly who: readonly OverviewPerson[];
	readonly id: string;
	readonly messageId: string | null;
}

/** The thread's topics: how many there are per bucket and each of them. */
export interface ThreadTopics {
	readonly counts: {
		readonly total: number;
		readonly done: number;
		readonly inProgress: number;
		readonly notStarted: number;
		readonly stuck: number;
		readonly waiting: number;
	};
	readonly items: readonly Topic[];
}

/**
 * A sub-agent of a swarm led from the thread (`sub_agents`, #612): its lead, its swarm and number, and its state. Count and
 * state only: never its brief or where it works.
 */
export interface OverviewSubAgent {
	/** The agent that leads the swarm; the sub-agent acts as it. */
	readonly leadId: string;
	readonly leadName: string;
	readonly swarmId: string;
	readonly number: number;
	/** "Anna's agent › sub-agent 2". */
	readonly label: string;
	/** `requested`, `running`, `stopping`, `done`, `failed`, `stopped`; a state a newer hub adds is kept. */
	readonly state: string;
	/** RFC 3339. */
	readonly since: string;
}

/** Where a thread stands now, as `get_thread_overview` says (#364). */
export interface ThreadOverview {
	readonly threadId: string;
	readonly state: string;
	readonly agents: readonly AgentActivity[];
	readonly waitingOn: readonly WaitingOn[];
	readonly references: readonly OverviewReference[];
	/** Only with an active GitHub connection: whether deliveries arrived lately; `false` shows "No live events" (#636). */
	readonly liveEvents: boolean | null;
	readonly participants: readonly OverviewPerson[];
	/** The sub-agents of the swarms led from the thread (#612); none from a hub that doesn't send them. */
	readonly subAgents: readonly OverviewSubAgent[];
	/** The Overview's own fields and the status shown (the deprecated `status` card is no longer read). */
	readonly overview: OverviewFields;
	readonly topics: ThreadTopics;
}

/** The panel's sections that fold, top to bottom; the head above them is fixed (#549, #652). */
export type OverviewSectionId = "progress" | "references";

/** The sections that fold, in order (`OverviewSectionId`). */
export const foldableSections: readonly OverviewSectionId[] = ["progress", "references"];

/** How a section looks: whether it is folded. A section with nothing to show is left out of the panel. */
export interface SectionViewModel {
	readonly id: OverviewSectionId;
	readonly title: string;
	readonly folded: boolean;
	/** The id the fold is remembered by (`sidebar.toggleSection`). */
	readonly foldKey: string;
}

/** How the head's tags are toned: the worst agent state wins. */
export type TagTone = "neutral" | "warning" | "danger";

/** A sub-agent's line, under its lead's in the `Agents` popover: "Anna's agent › sub-agent 2 · working". */
export interface SubAgentRowViewModel {
	/** `swm_…/2`. */
	readonly id: string;
	/** `working` while it runs, `plain` while it waits for a runner or stops. */
	readonly kind: "plain" | "working";
	readonly text: string;
}

/**
 * One agent's line in the `Agents` popover (#690): the line of an agent in a turn as the working line says it, else
 * `idle`; the sub-agents of the swarms it leads from the thread under it.
 */
export interface AgentRowViewModel {
	readonly id: string;
	readonly kind: "plain" | "working" | "failed" | "stalled" | "idle";
	readonly text: string;
	readonly note: string | null;
	readonly queued: string | null;
	/** "Copy terminal command" (#413): only on your own agent's open session in this thread. */
	readonly copyTail: SessionTail | null;
	readonly subAgents: readonly SubAgentRowViewModel[];
}

/**
 * `Agents: 3 · 1 working` (#690): the agents that took part in the thread and the sub-agents at work of swarms led from
 * it, and how many of them are in a turn now (nothing after the count when none is). A button opening their lines when
 * there are any, a plain tag when there are none.
 */
export interface AgentsTagViewModel {
	readonly label: string;
	readonly count: number;
	/** How many of them are in a turn now (failed and stalled ones are not). */
	readonly working: number;
	readonly tone: TagTone;
	/** An icon beside a tone that is not neutral, so colour is never the only cue. */
	readonly icon: IconName | null;
	/** The popover's title. */
	readonly title: string;
	readonly rows: readonly AgentRowViewModel[];
}

/** `Waiting on you: 1`: only while an open ask or handoff of the thread waits on you. */
export interface WaitingOnYouTagViewModel {
	readonly label: string;
	readonly count: number;
	/** The first one's message, to jump to; null when the hub names none. */
	readonly messageId: string | null;
}

/**
 * The head (#549, #652): the status, the agents tag, what waits on you and the goal. The status is a badge with an
 * icon, never colour alone.
 */
export interface SummaryViewModel {
	readonly status: {
		/** `running`, `waiting`, `blocked`, `done`, `idle`; a status a newer hub adds is kept. */
		readonly id: string;
		readonly label: string;
		readonly tone: BadgeTone;
		readonly icon: IconName;
	};
	readonly agents: AgentsTagViewModel;
	/** Null while nothing waits on you. */
	readonly waitingOnYou: WaitingOnYouTagViewModel | null;
	/** The goal, or what is missing. */
	readonly goal: { readonly text: string | null; readonly empty: string };
}

/** A participant: round with initials for a person, a hexagon for an agent. */
export interface PersonRowViewModel {
	readonly key: string;
	readonly name: string;
	/** "@anna", "@anna/agent". */
	readonly handle: string;
	readonly shape: "round" | "hexagon" | "square";
	readonly initials: string | null;
	/** An agent's profile; null for a person. */
	readonly href: string | null;
	/** The unit colour ("1"–"8"). */
	readonly unit: string;
}

/** The people row: the first eight, and the rest behind `+3`. */
export interface PeopleViewModel {
	readonly label: string;
	/** "+3". */
	readonly moreText: string;
	/** "3 more people". */
	readonly moreLabel: string;
	readonly shown: readonly PersonRowViewModel[];
	readonly more: readonly PersonRowViewModel[];
}

/** One segment of the progress bar; `share` is its part of the whole, 0–1. */
interface ProgressSegmentViewModel {
	readonly bucket: string;
	readonly label: string;
	readonly count: number;
	readonly share: number;
	readonly tone: BadgeTone;
}

export interface TopicRowViewModel {
	readonly key: string;
	readonly kindLabel: string;
	readonly title: string;
	readonly bucket: { readonly label: string; readonly tone: BadgeTone };
	/** "Anna, Bob"; null when nobody is known or the row says who it waits on (`waiting`). */
	readonly who: string | null;
	/** "Waiting on Anna, Bob · since Dec 1, 10:30": an open ask or handoff; null for the other topics. */
	readonly waiting: string | null;
	/** The message to jump to; null when the topic has none. */
	readonly messageId: string | null;
}

/** The Progress: a counts line, a bar of segments and the topics (without pull requests and issues). */
export interface ProgressViewModel {
	/** "7 topics · 3 done · 1 in progress"; buckets with none are left out. */
	readonly line: string;
	readonly segments: readonly ProgressSegmentViewModel[];
	readonly rows: readonly TopicRowViewModel[];
}

export interface ThreadOverviewViewModel {
	/** `loading` while there is nothing to show yet; `failed` when the first read failed. */
	readonly status: "loading" | "ready" | "failed";
	/** "Add someone" has a reply box to start a mention in. */
	readonly canAddSomeone: boolean;
	readonly summary: SummaryViewModel;
	readonly people: PeopleViewModel;
	/** The sections that have something to show, in order; an empty one is left out. */
	readonly sections: readonly OverviewSectionId[];
	/** Said when no section has anything; null otherwise. */
	readonly nothing: string | null;
	readonly progress: SectionViewModel & { readonly progress: ProgressViewModel | null };
	readonly references: SectionViewModel & {
		readonly rows: readonly ReferenceRowViewModel[];
		/** The thread, for "Unlink" on a Linear issue. */
		readonly threadId: string;
		/** "No live events" (quiet); null otherwise. */
		readonly note: string | null;
	};
}
