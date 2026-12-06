import type { AgentActivity } from "@/features/activity";
import type { BadgeTone } from "@/shared/ui/badge";

/** Someone a thread item waits on, or who took part (an `Actor` of the API). */
export interface OverviewPerson {
	readonly id: string;
	readonly type: string;
	readonly handle: string;
	readonly name: string;
	/** For an agent, the person it acts for: it takes their unit colour, so the two read as one (ADR-0005). */
	readonly ownerId: string | null;
}

/** An open ask, an unfinished handoff or an open task, and who it waits on. */
export interface WaitingOn {
	/** `ask`, `handoff` or `task`; a kind a newer hub adds is kept as it is. */
	readonly kind: string;
	readonly id: string;
	readonly title: string;
	/** The item's own state (`open`, `requested`, `claimed`…). */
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
	/** The ask, handoff, task, agent or message the entry is about (a message for `reference_linked`). */
	readonly subjectId: string;
	readonly title: string;
	readonly state: string | null;
}

/** Where a thread stands now, as `get_thread_overview` says (#364). */
export interface ThreadOverview {
	readonly threadId: string;
	readonly state: string;
	readonly agents: readonly AgentActivity[];
	readonly waitingOn: readonly WaitingOn[];
	readonly references: readonly OverviewReference[];
	readonly participants: readonly OverviewPerson[];
	readonly activity: { readonly items: readonly ActivityEntry[]; readonly more: boolean };
}

/** The panel's sections, top to bottom. Summary (#302) and Progress (#278) have their places before these. */
export type OverviewSectionId = "agents" | "waiting" | "references" | "participants" | "activity";

export const overviewSectionIds: readonly OverviewSectionId[] = [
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

export interface AgentRowViewModel {
	readonly id: string;
	readonly kind: "plain" | "working" | "failed" | "stalled";
	readonly text: string;
	readonly note: string | null;
	readonly queued: string | null;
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

export interface ThreadOverviewViewModel {
	/** `loading` while there is nothing to show yet; `failed` when the first read failed. */
	readonly status: "loading" | "ready" | "failed";
	/** "Add someone" has a reply box to start a mention in. */
	readonly canAddSomeone: boolean;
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
