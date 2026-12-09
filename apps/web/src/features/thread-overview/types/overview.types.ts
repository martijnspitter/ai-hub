import type { AgentActivity } from "@/features/activity";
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

/** A pull request or issue the thread mentions or links. `state` is `unknown` when no card said. */
export interface OverviewReference {
	readonly kind: string;
	readonly repo: string;
	readonly number: number;
	readonly url: string;
	readonly label: string;
	readonly title: string | null;
	readonly state: string;
}

/** One entry of the thread's activity, newest first. */
export interface ActivityEntry {
	readonly type: string;
	/** RFC 3339. */
	readonly at: string;
	readonly actor: OverviewPerson | null;
	/** The ask, handoff, agent or message the entry is about (a message for `reference_linked`). */
	readonly subjectId: string;
	readonly title: string;
	readonly state: string | null;
}

/** One thing the agents decided; `messageId` is where, when they said. */
interface OverviewDecision {
	readonly text: string;
	readonly messageId: string | null;
}

/** One open point of the Overview. `state` is as the agent set it (a state a newer hub adds is kept). */
interface OverviewOpenPoint {
	readonly text: string;
	readonly state: string;
	/** The owner's display name, when the hub knows who it is. */
	readonly owner: string | null;
}

/** One step of the Overview; `state` keeps a value a newer hub adds. */
interface OverviewStep {
	readonly title: string;
	readonly state: string;
}

/** The fields the thread's agents keep current (`overview` of the response, #548) and the status shown. */
export interface OverviewFields {
	/** 0 when nothing was ever set. */
	readonly version: number;
	/** The status shown: what the agent said, overruled by the facts. `running`, `waiting`, `blocked`, `done`, `idle`; a value a newer hub adds is kept. */
	readonly status: string;
	readonly goal: string;
	readonly decisions: readonly OverviewDecision[];
	readonly openPoints: readonly OverviewOpenPoint[];
	readonly steps: readonly OverviewStep[];
	/** RFC 3339: when an agent last changed it; null when nothing was ever set. */
	readonly updatedAt: string | null;
	/** Who changed it last, by display name. */
	readonly updatedBy: string | null;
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

/** Where a thread stands now, as `get_thread_overview` says (#364). */
export interface ThreadOverview {
	readonly threadId: string;
	readonly state: string;
	readonly agents: readonly AgentActivity[];
	readonly waitingOn: readonly WaitingOn[];
	readonly references: readonly OverviewReference[];
	readonly participants: readonly OverviewPerson[];
	/** The Overview's own fields and the status shown (the deprecated `status` card is no longer read). */
	readonly overview: OverviewFields;
	readonly topics: ThreadTopics;
	readonly activity: { readonly items: readonly ActivityEntry[]; readonly more: boolean };
}

/** The panel's sections that fold, top to bottom; the Summary above them is fixed (#549). */
export type OverviewSectionId =
	| "progress"
	| "decisions"
	| "agents"
	| "waiting"
	| "references"
	| "participants"
	| "activity";

/** The sections that fold, in order (`OverviewSectionId`). */
export const foldableSections: readonly OverviewSectionId[] = [
	"progress",
	"decisions",
	"agents",
	"waiting",
	"references",
	"participants",
	"activity",
];

/** How many activity entries a thread's panel asks for at first, and how many more each "Show more" adds. */
export const ACTIVITY_PAGE = 20;
/** The most the API gives (`activity_limit`). */
export const ACTIVITY_MAX = 100;

/** How a section looks: whether it is folded and what it says when it has nothing. */
export interface SectionViewModel {
	readonly id: OverviewSectionId;
	readonly title: string;
	readonly folded: boolean;
	/** The id the fold is remembered by (`sidebar.toggleSection`). */
	readonly foldKey: string;
	/** Said instead of the items; null while there are items. */
	readonly empty: string | null;
}

/** One item of the Summary: its value, or `null` and what it says instead. */
interface SummaryItem {
	readonly text: string | null;
	readonly empty: string;
}

/**
 * The Summary (#549): fixed above the folding sections, always the same four items. The status is a badge with an
 * icon, never colour alone.
 */
export interface SummaryViewModel {
	readonly title: SummaryItem;
	readonly status: {
		/** `running`, `waiting`, `blocked`, `done`, `idle`; a status a newer hub adds is kept. */
		readonly id: string;
		readonly label: string;
		readonly tone: BadgeTone;
		readonly icon: IconName;
	};
	/** "3 agents · 1 working"; the agents the Overview knows. */
	readonly agents: SummaryItem & { readonly total: number; readonly working: number };
	readonly goal: SummaryItem;
}

/** Decisions: what the Overview says was decided, what is open and the steps, owners as the author wrote them. */
export interface DecisionsViewModel {
	readonly decisions: readonly {
		readonly key: string;
		readonly text: string;
		readonly messageId: string | null;
	}[];
	readonly openPoints: readonly {
		readonly key: string;
		readonly text: string;
		readonly state: { readonly label: string; readonly tone: BadgeTone };
		/** "Anna has it"; null when nobody has it. */
		readonly owner: string | null;
	}[];
	readonly steps: readonly {
		readonly key: string;
		readonly title: string;
		readonly state: { readonly label: string; readonly tone: BadgeTone };
	}[];
	/** "Updated 2 hours ago by Anna's agent"; null while nothing was set. */
	readonly updated: string | null;
}

interface AgentRowViewModel {
	readonly id: string;
	readonly kind: "plain" | "working" | "failed" | "stalled";
	readonly text: string;
	readonly note: string | null;
	readonly queued: string | null;
	/** "Copy terminal command" (#413): only on your own agent's open session in this thread. */
	readonly copyTail: { readonly sessionId: string; readonly runnerName: string | null } | null;
}

export interface WaitingRowViewModel {
	readonly id: string;
	readonly kindLabel: string;
	readonly title: string;
	/** "Waiting on Anna, Bob · since Dec 1, 10:30" / "Nobody has taken it yet · since …". */
	readonly meta: string;
}

export interface ReferenceRowViewModel {
	readonly key: string;
	readonly label: string;
	readonly title: string | null;
	readonly url: string;
	readonly kindLabel: string;
	readonly state: { readonly label: string; readonly tone: BadgeTone };
}

/** A participant: round with initials for a person, a hexagon with an `Agent` badge for an agent. */
export interface PersonRowViewModel {
	readonly key: string;
	readonly name: string;
	/** "@anna", "@anna/agent". */
	readonly handle: string;
	readonly shape: "round" | "hexagon" | "square";
	readonly initials: string | null;
	readonly isAgent: boolean;
	/** An agent's id, to link its profile. */
	readonly agentId: string | null;
	/** The unit colour ("1"–"8"). */
	readonly unit: string;
}

export interface ActivityRowViewModel {
	readonly key: string;
	readonly text: string;
	readonly time: string;
	/** The message to jump to; null when the entry has none. */
	readonly messageId: string | null;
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
	/** "Anna, Bob"; null when nobody is known. */
	readonly who: string | null;
	/** The message to jump to; null when the topic has none. */
	readonly messageId: string | null;
}

/** The Progress: a counts line, a bar of segments and the topics. */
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
	/** `card` is null while the thread has no decisions or open points (`empty` then says so). */
	readonly decisions: SectionViewModel & { readonly card: DecisionsViewModel | null };
	/** `progress` is null while the thread has no topics (`empty` then says so). */
	readonly progress: SectionViewModel & { readonly progress: ProgressViewModel | null };
	readonly agents: SectionViewModel & { readonly rows: readonly AgentRowViewModel[] };
	readonly waiting: SectionViewModel & { readonly rows: readonly WaitingRowViewModel[] };
	readonly references: SectionViewModel & { readonly rows: readonly ReferenceRowViewModel[] };
	readonly participants: SectionViewModel & { readonly rows: readonly PersonRowViewModel[] };
	readonly activity: SectionViewModel & {
		readonly rows: readonly ActivityRowViewModel[];
		/** "Show more" while the hub has more entries and we may ask for them; null otherwise. */
		readonly showMore: string | null;
	};
}
