import { formatDateTime } from "@/core/i18n/format";
import { translate } from "@/core/i18n/translate";
import { toActivityLines } from "@/features/activity";
import type { SessionTailLookup } from "@/features/agent";
import { referenceRow } from "@/features/references";
import { initialsOf, unitOf } from "@/shared/lib/author-mark";
import { paths } from "@/shared/lib/paths";
import type { BadgeTone } from "@/shared/ui/badge";
import type { IconName } from "@/shared/ui/icon";
import type {
	AgentRowViewModel,
	AgentsTagViewModel,
	OverviewPerson,
	OverviewSectionId,
	PeopleViewModel,
	PersonRowViewModel,
	ProgressViewModel,
	SectionViewModel,
	SummaryViewModel,
	TagTone,
	ThreadOverview,
	ThreadOverviewViewModel,
	ThreadTopics,
	Topic,
	TopicRowViewModel,
	WaitingOn,
	WaitingOnYouTagViewModel,
} from "../types/overview.types";

/** What a fold is remembered by: the sidebar's per-browser list of folded sections (`sidebar.toggleSection`). */
export const foldKeyOf = (id: OverviewSectionId): string => `overview.${id}`;

/** How many people the avatar row shows before `+n`. */
export const PEOPLE_SHOWN = 8;

export interface OverviewContext {
	/** `loading` until the first read answered; `failed` when it did not. Once there is an overview it is `ready`. */
	readonly load: "loading" | "ready" | "failed";
	/** The sections folded in this browser (`foldKeyOf`). */
	readonly folded: readonly string[];
	/** Ids of the messages I posted in the thread, for "your message is next". */
	readonly myMessageIds: ReadonlySet<string>;
	/** Who I am, for what waits on me (`waiting_on[].who`). */
	readonly myUserId?: string | null;
	/** The reply box is on screen: "Add someone" can start a mention in it. */
	readonly canAddSomeone: boolean;
	/** Milliseconds since the epoch, for a wake nobody picked up. */
	readonly now: number;
	/** The thread, and which of your agent's sessions may copy their terminal command (#413). */
	readonly threadId?: string;
	readonly tails?: SessionTailLookup;
}

const titles: Record<OverviewSectionId, Parameters<typeof translate>[0]> = {
	progress: "overview.progress",
	references: "overview.references",
};

function section(id: OverviewSectionId, ctx: OverviewContext): SectionViewModel {
	const foldKey = foldKeyOf(id);
	return { id, title: translate(titles[id]), folded: ctx.folded.includes(foldKey), foldKey };
}

const statusStates: Record<
	string,
	{ key: Parameters<typeof translate>[0]; tone: BadgeTone; icon: IconName }
> = {
	running: { key: "overview.summary.state.running", tone: "accent", icon: "running" },
	waiting: { key: "overview.summary.state.waiting", tone: "warning", icon: "waiting" },
	blocked: { key: "overview.summary.state.blocked", tone: "danger", icon: "blocked" },
	done: { key: "overview.summary.state.done", tone: "success", icon: "done" },
	idle: { key: "overview.summary.state.idle", tone: "neutral", icon: "idle" },
};

/** The agents tag's tone: red when one failed, amber when one is stalled, else neutral (the worst wins). */
const toneOf = (lines: readonly { readonly kind: string }[]): TagTone =>
	lines.some((l) => l.kind === "failed")
		? "danger"
		: lines.some((l) => l.kind === "stalled")
			? "warning"
			: "neutral";

const toneIcons: Record<TagTone, IconName | null> = {
	neutral: null,
	warning: "waiting",
	danger: "blocked",
};

/**
 * The `Agents: n` tag and the lines of its popover. The one place that says which agents count: #612 decides whether
 * sub-agents do, and changes only this.
 */
function agentsTag(rows: readonly AgentRowViewModel[]): AgentsTagViewModel {
	return {
		label: translate("overview.tag.agents", { count: rows.length }),
		count: rows.length,
		tone: toneOf(rows),
		icon: toneIcons[toneOf(rows)],
		title: translate("overview.agents"),
		rows,
	};
}

/** The topic's message: its own, else an id that is a message (an open point's or step's id is the thread's, #600). */
const messageOf = (topic: Pick<Topic, "id" | "kind" | "messageId">): string | null =>
	topic.messageId ??
	(topic.id.startsWith("msg_") && topic.kind !== "open_point" && topic.kind !== "step"
		? topic.id
		: null);

const names = (people: readonly OverviewPerson[]) => people.map((p) => p.name).join(", ");

/** What waits on me, jumping to the first one's message (found among the topics by id). */
function waitingOnYouTag(
	overview: ThreadOverview | undefined,
	ctx: OverviewContext,
): WaitingOnYouTagViewModel | null {
	if (!overview || !ctx.myUserId) {
		return null;
	}
	const mine = overview.waitingOn.filter((w) => w.who.some((p) => p.id === ctx.myUserId));
	const first = mine[0];
	if (!first) {
		return null;
	}
	const topic = overview.topics.items.find((t) => t.id === first.id);
	return {
		label: translate("overview.tag.waitingOnYou", { count: mine.length }),
		count: mine.length,
		messageId: topic ? messageOf(topic) : first.id.startsWith("msg_") ? first.id : null,
	};
}

/** The head's status badge, tags and goal; the goal says what is missing when unset (#549). */
function summaryOf(
	overview: ThreadOverview | undefined,
	agents: readonly AgentRowViewModel[],
	ctx: OverviewContext,
): SummaryViewModel {
	const id = overview?.overview.status ?? "idle";
	const known = statusStates[id];
	return {
		status: {
			id,
			label: known ? translate(known.key) : id,
			tone: known?.tone ?? "neutral",
			icon: known?.icon ?? "idle",
		},
		agents: agentsTag(agents),
		waitingOnYou: waitingOnYouTag(overview, ctx),
		goal: { text: overview?.overview.goal || null, empty: translate("overview.summary.goal.none") },
	};
}

type Counts = ThreadTopics["counts"];

/** The buckets in the order the line and the bar say them. */
const buckets: ReadonlyArray<{
	bucket: string;
	count: (c: Counts) => number;
	key: Parameters<typeof translate>[0];
	tone: BadgeTone;
}> = [
	{ bucket: "done", count: (c) => c.done, key: "overview.progress.bucket.done", tone: "success" },
	{
		bucket: "in_progress",
		count: (c) => c.inProgress,
		key: "overview.progress.bucket.in_progress",
		tone: "accent",
	},
	{
		bucket: "not_started",
		count: (c) => c.notStarted,
		key: "overview.progress.bucket.not_started",
		tone: "neutral",
	},
	{ bucket: "stuck", count: (c) => c.stuck, key: "overview.progress.bucket.stuck", tone: "danger" },
	{
		bucket: "waiting",
		count: (c) => c.waiting,
		key: "overview.progress.bucket.waiting",
		tone: "warning",
	},
];

const topicKinds: Record<string, Parameters<typeof translate>[0]> = {
	open_point: "overview.progress.kind.open_point",
	step: "overview.progress.kind.step",
	ask: "overview.waiting.kind.ask",
	handoff: "overview.waiting.kind.handoff",
};

/** "Waiting on Anna, Bob · since Dec 1, 10:30" / "Nobody has taken it yet · since …". */
function waitingMeta(item: WaitingOn): string {
	return translate("overview.waiting.meta", {
		who:
			item.who.length > 0
				? translate("overview.waiting.who", { names: names(item.who) })
				: translate("overview.waiting.nobody"),
		time: formatDateTime(item.since),
	});
}

/** A topic's row; a kind or bucket we don't know reads as its own word. An open ask or handoff also says who it waits on. */
function topicRow(topic: Topic, index: number, waiting: WaitingOn | undefined): TopicRowViewModel {
	const bucket = buckets.find((b) => b.bucket === topic.bucket);
	const kind = topicKinds[topic.kind];
	return {
		key: `${index}/${topic.kind}/${topic.id}`,
		kindLabel: kind ? translate(kind) : topic.kind,
		title: topic.title,
		bucket: bucket
			? { label: translate(bucket.key), tone: bucket.tone }
			: { label: topic.bucket, tone: "neutral" },
		who: !waiting && topic.who.length > 0 ? names(topic.who) : null,
		waiting: waiting ? waitingMeta(waiting) : null,
		messageId: messageOf(topic),
	};
}

/** The counts the topics add up to: the hub's own include pull requests and issues, which Links shows. */
function countsOf(topics: readonly Topic[]): Counts {
	const n = (bucket: string) => topics.filter((t) => t.bucket === bucket).length;
	return {
		total: topics.length,
		done: n("done"),
		inProgress: n("in_progress"),
		notStarted: n("not_started"),
		stuck: n("stuck"),
		waiting: n("waiting"),
	};
}

/**
 * The topics without pull requests and issues (Links is their one place), those waiting on someone first, then the
 * counts line, the bar's segments (only buckets that have topics) and the rows.
 */
function progressOf(overview: ThreadOverview): ProgressViewModel | null {
	const waitingById = new Map(overview.waitingOn.map((w) => [w.id, w]));
	const own = overview.topics.items.filter((t) => t.kind !== "reference");
	if (own.length === 0) {
		return null;
	}
	const counts = countsOf(own);
	const present = buckets.filter((b) => b.count(counts) > 0);
	const rows = own
		.map((t, i) => topicRow(t, i, waitingById.get(t.id)))
		.sort((a, b) => Number(b.waiting !== null) - Number(a.waiting !== null));
	return {
		line: [
			translate(counts.total === 1 ? "overview.progress.total.one" : "overview.progress.total", {
				count: counts.total,
			}),
			...present.map((b) =>
				translate("overview.progress.count", {
					count: b.count(counts),
					bucket: translate(b.key).toLowerCase(),
				}),
			),
		].join(" · "),
		segments: present.map((b) => ({
			bucket: b.bucket,
			label: translate(b.key),
			count: b.count(counts),
			share: b.count(counts) / counts.total,
			tone: b.tone,
		})),
		rows,
	};
}

function personRow(person: OverviewPerson): PersonRowViewModel {
	const shape = person.type === "agent" ? "hexagon" : person.type === "user" ? "round" : "square";
	return {
		key: person.id,
		name: person.name,
		handle: translate("actor.handle", { handle: person.handle }),
		shape,
		initials: shape === "round" ? initialsOf(person.name) : null,
		href: shape === "hexagon" ? paths.agentProfile(person.id) : null,
		unit: unitOf(person.ownerId ?? person.id),
	};
}

/** The first eight people, and the rest for the `+n` popover. */
export function peopleOf(people: readonly OverviewPerson[]): PeopleViewModel {
	const rows = people.map(personRow);
	return {
		label: translate("overview.people"),
		moreText: translate("overview.people.moreText", { count: rows.length - PEOPLE_SHOWN }),
		moreLabel: translate("overview.people.more", { count: rows.length - PEOPLE_SHOWN }),
		shown: rows.slice(0, PEOPLE_SHOWN),
		more: rows.slice(PEOPLE_SHOWN),
	};
}

/**
 * The thread panel from the hub's overview (#390, #652): the head (the status, the agents and waiting-on-you tags,
 * the goal), the people, and the sections that have something: Progress (its topics, those waiting on someone first)
 * and Links (pull requests and issues). An empty section is left out; when both are, `nothing` says so.
 */
export function toThreadOverviewViewModel(
	overview: ThreadOverview | undefined,
	ctx: OverviewContext,
): ThreadOverviewViewModel {
	const agents: AgentRowViewModel[] = overview
		? toActivityLines(overview.agents, { myMessageIds: ctx.myMessageIds, now: ctx.now }).map(
				(line) => ({
					id: line.id,
					kind: line.kind,
					text: line.text,
					note: line.note,
					queued: line.queued,
					copyTail: ctx.threadId ? (ctx.tails?.ofThread(ctx.threadId, line.id) ?? null) : null,
				}),
			)
		: [];
	const references = overview?.references.map(referenceRow) ?? [];
	const progress = overview ? progressOf(overview) : null;
	const sections: OverviewSectionId[] = [
		...(progress ? (["progress"] as const) : []),
		...(references.length > 0 ? (["references"] as const) : []),
	];
	return {
		canAddSomeone: ctx.canAddSomeone,
		summary: summaryOf(overview, agents, ctx),
		people: peopleOf(overview?.participants ?? []),
		sections,
		nothing: sections.length === 0 ? translate("overview.nothing") : null,
		progress: { ...section("progress", ctx), progress },
		status: overview ? "ready" : ctx.load === "failed" ? "failed" : "loading",
		references: {
			...section("references", ctx),
			rows: references,
			threadId: overview?.threadId ?? "",
			note: overview?.liveEvents === false ? translate("overview.references.noLiveEvents") : null,
		},
	};
}
