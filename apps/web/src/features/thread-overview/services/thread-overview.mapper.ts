import { formatDateTime, formatRelative } from "@/core/i18n/format";
import { translate } from "@/core/i18n/translate";
import { toActivityLines } from "@/features/activity";
import type { SessionTailLookup } from "@/features/agent";
import { initialsOf, unitOf } from "@/shared/lib/author-mark";
import type { BadgeTone } from "@/shared/ui/badge";
import type { IconName } from "@/shared/ui/icon";
import {
	ACTIVITY_MAX,
	type ActivityEntry,
	type ActivityRowViewModel,
	type DecisionsViewModel,
	type OverviewFields,
	type OverviewPerson,
	type OverviewReference,
	type OverviewSectionId,
	type PersonRowViewModel,
	type ProgressViewModel,
	type ReferenceRowViewModel,
	type SectionViewModel,
	type SummaryViewModel,
	type ThreadOverview,
	type ThreadOverviewViewModel,
	type ThreadTopics,
	type Topic,
	type TopicRowViewModel,
	type WaitingOn,
	type WaitingRowViewModel,
} from "../types/overview.types";

/** What a fold is remembered by: the sidebar's per-browser list of folded sections (`sidebar.toggleSection`). */
export const foldKeyOf = (id: OverviewSectionId): string => `overview.${id}`;

export interface OverviewContext {
	/** `loading` until the first read answered; `failed` when it did not. Once there is an overview it is `ready`. */
	readonly load: "loading" | "ready" | "failed";
	/** The sections folded in this browser (`foldKeyOf`). */
	readonly folded: readonly string[];
	/** How many activity entries were asked for. */
	readonly activityLimit: number;
	/** Ids of the messages I posted in the thread, for "your message is next". */
	readonly myMessageIds: ReadonlySet<string>;
	/** The reply box is on screen: "Add someone" can start a mention in it. */
	readonly canAddSomeone: boolean;
	/** Milliseconds since the epoch, for a wake nobody picked up. */
	readonly now: number;
	/** The thread's title, for the Summary. */
	readonly title?: string;
	/** The thread, and which of your agent's sessions may copy their terminal command (#413). */
	readonly threadId?: string;
	readonly tails?: SessionTailLookup;
}

const titles: Record<OverviewSectionId, Parameters<typeof translate>[0]> = {
	progress: "overview.progress",
	decisions: "overview.decisions",
	agents: "overview.agents",
	waiting: "overview.waiting",
	references: "overview.references",
	participants: "overview.participants",
	activity: "overview.activity",
};

const empties: Record<OverviewSectionId, Parameters<typeof translate>[0]> = {
	progress: "overview.progress.none",
	decisions: "overview.decisions.none",
	agents: "overview.agents.none",
	waiting: "overview.waiting.none",
	references: "overview.references.none",
	participants: "overview.participants.none",
	activity: "overview.activity.none",
};

function section(id: OverviewSectionId, count: number, ctx: OverviewContext): SectionViewModel {
	const foldKey = foldKeyOf(id);
	return {
		id,
		title: translate(titles[id]),
		folded: ctx.folded.includes(foldKey),
		foldKey,
		empty: count === 0 ? translate(empties[id]) : null,
	};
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

const stepStates: Record<string, { key: Parameters<typeof translate>[0]; tone: BadgeTone }> = {
	pending: { key: "overview.summary.step.pending", tone: "neutral" },
	working: { key: "overview.summary.step.working", tone: "accent" },
	blocked: { key: "overview.summary.step.blocked", tone: "warning" },
	done: { key: "overview.summary.step.done", tone: "success" },
	failed: { key: "overview.summary.step.failed", tone: "danger" },
};

const pointStates: Record<string, { key: Parameters<typeof translate>[0]; tone: BadgeTone }> = {
	open: { key: "overview.summary.point.open", tone: "neutral" },
	in_progress: { key: "overview.summary.point.in_progress", tone: "accent" },
	done: { key: "overview.summary.point.done", tone: "success" },
	stuck: { key: "overview.summary.point.stuck", tone: "danger" },
};

/** How many decisions, open points and steps the Overview holds: the Decisions section's items. */
const decisionCount = (o: OverviewFields): number =>
	o.decisions.length + o.openPoints.length + o.steps.length;

/** The Overview's decisions, open points and steps; a point state we don't know reads as open. */
function decisionsCard(o: OverviewFields, now: number): DecisionsViewModel {
	return {
		decisions: o.decisions.map((d, i) => ({
			key: `${i}/${d.text}`,
			text: d.text,
			messageId: d.messageId,
		})),
		openPoints: o.openPoints.map((p, i) => {
			const known = pointStates[p.state] ?? pointStates.open;
			return {
				key: `${i}/${p.text}`,
				text: p.text,
				state: {
					label: translate(known?.key ?? "overview.summary.point.open"),
					tone: known?.tone ?? "neutral",
				},
				owner: p.owner ? translate("overview.summary.owner", { name: p.owner }) : null,
			};
		}),
		steps: o.steps.map((st, i) => {
			const known = stepStates[st.state];
			return {
				key: `${i}/${st.title}`,
				title: st.title,
				state: known
					? { label: translate(known.key), tone: known.tone }
					: { label: st.state, tone: "neutral" },
			};
		}),
		updated:
			o.updatedAt === null
				? null
				: translate(o.updatedBy ? "overview.summary.updatedBy" : "overview.summary.updated", {
						time: formatRelative(o.updatedAt, now),
						name: o.updatedBy ?? "",
					}),
	};
}

/** The Summary's four items: each says what is missing when it has no value (#549). The status is the one the hub shows. */
function summaryOf(overview: ThreadOverview | undefined, ctx: OverviewContext): SummaryViewModel {
	const id = overview?.overview.status ?? "idle";
	const known = statusStates[id];
	const total = overview?.agents.length ?? 0;
	const working =
		overview?.agents.filter((a) => a.state === "working" || a.state === "starting").length ?? 0;
	const agents =
		total === 0
			? null
			: [
					translate(total === 1 ? "overview.summary.agents.one" : "overview.summary.agents", {
						count: total,
					}),
					translate("overview.summary.working", { count: working }),
				].join(" · ");
	return {
		title: { text: ctx.title || null, empty: translate("overview.summary.title.none") },
		status: {
			id,
			label: known ? translate(known.key) : id,
			tone: known?.tone ?? "neutral",
			icon: known?.icon ?? "idle",
		},
		agents: { text: agents, empty: translate("overview.summary.agents.none"), total, working },
		goal: { text: overview?.overview.goal || null, empty: translate("overview.summary.goal.none") },
	};
}

/** The buckets in the order the line and the bar say them. */
const buckets: ReadonlyArray<{
	bucket: string;
	count: (c: ThreadTopics["counts"]) => number;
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
	reference: "overview.progress.kind.reference",
};

/** A topic's row; a kind or bucket we don't know reads as its own word. */
function topicRow(topic: Topic, index: number): TopicRowViewModel {
	const bucket = buckets.find((b) => b.bucket === topic.bucket);
	const kind = topicKinds[topic.kind];
	return {
		key: `${index}/${topic.kind}/${topic.id}`,
		kindLabel: kind ? translate(kind) : topic.kind,
		title: topic.title,
		bucket: bucket
			? { label: translate(bucket.key), tone: bucket.tone }
			: { label: topic.bucket, tone: "neutral" },
		who: topic.who.length > 0 ? topic.who.map((p) => p.name).join(", ") : null,
		messageId:
			topic.messageId ??
			// An open point's or step's id is the thread's (#600), not a message to jump to.
			(topic.id.startsWith("msg_") && topic.kind !== "open_point" && topic.kind !== "step"
				? topic.id
				: null),
	};
}

/** The counts line, the bar's segments (only buckets that have topics) and the rows. */
function progressOf(topics: ThreadTopics): ProgressViewModel {
	const { counts } = topics;
	const present = buckets.filter((b) => b.count(counts) > 0);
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
			share: counts.total > 0 ? b.count(counts) / counts.total : 0,
			tone: b.tone,
		})),
		rows: topics.items.map(topicRow),
	};
}

const names = (people: readonly OverviewPerson[]) => people.map((p) => p.name).join(", ");

export function waitingRow(item: WaitingOn): WaitingRowViewModel {
	const kindLabel =
		item.kind === "ask"
			? translate("overview.waiting.kind.ask")
			: item.kind === "handoff"
				? translate("overview.waiting.kind.handoff")
				: item.kind;
	return {
		id: item.id,
		kindLabel,
		title: item.title,
		meta: translate("overview.waiting.meta", {
			who:
				item.who.length > 0
					? translate("overview.waiting.who", { names: names(item.who) })
					: translate("overview.waiting.nobody"),
			time: formatDateTime(item.since),
		}),
	};
}

const referenceKinds: Record<string, Parameters<typeof translate>[0]> = {
	pull_request: "overview.references.kind.pull_request",
	issue: "overview.references.kind.issue",
	either: "overview.references.kind.either",
};

const referenceStates: Record<string, { key: Parameters<typeof translate>[0]; tone: BadgeTone }> = {
	open: { key: "overview.references.state.open", tone: "success" },
	draft: { key: "overview.references.state.draft", tone: "neutral" },
	merged: { key: "overview.references.state.merged", tone: "accent" },
	closed: { key: "overview.references.state.closed", tone: "danger" },
};

/** A pull request or issue with its state; a state the hub says as `unknown` (or one we don't know) says so. */
export function referenceRow(item: OverviewReference): ReferenceRowViewModel {
	const known = referenceStates[item.state];
	const kind = referenceKinds[item.kind];
	return {
		key: item.url,
		label: item.label,
		title: item.title,
		url: item.url,
		kindLabel: kind ? translate(kind) : translate("overview.references.kind.either"),
		state: known
			? { label: translate(known.key), tone: known.tone }
			: { label: translate("overview.references.state.unknown"), tone: "neutral" },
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
		isAgent: shape === "hexagon",
		agentId: shape === "hexagon" ? person.id : null,
		unit: unitOf(person.ownerId ?? person.id),
	};
}

/** "Anna's agent set blocked: waiting on the staging DB": the status it set and the goal (or the fields) it changed. */
function overviewUpdatedText(who: string, entry: ActivityEntry): string {
	const status = entry.state;
	if (status && entry.title !== "") {
		return translate("overview.activity.overview_set_title", { who, status, title: entry.title });
	}
	if (status) {
		return translate("overview.activity.overview_set", { who, status });
	}
	return entry.title !== ""
		? translate("overview.activity.overview_updated_title", { who, title: entry.title })
		: translate("overview.activity.overview_updated", { who });
}

/** One line of the activity: who did what, the way the entry's type says it. */
export function activityRow(entry: ActivityEntry): ActivityRowViewModel {
	const who = entry.actor?.name ?? translate("overview.activity.someone");
	const state = entry.state ?? entry.title;
	const text = (() => {
		switch (entry.type) {
			case "ask_asked":
				return translate("overview.activity.ask_asked", { who, title: entry.title });
			case "ask_answered":
				return translate("overview.activity.ask_answered", { who, title: entry.title });
			case "handoff_requested":
				return translate("overview.activity.handoff_requested", { who, title: entry.title });
			case "handoff_updated":
				return translate("overview.activity.handoff_updated", { state, title: entry.title });
			case "reference_linked":
				return translate("overview.activity.reference_linked", { title: entry.title });
			case "agent_state":
				return translate("overview.activity.agent_state", { who, state });
			case "thread_closed":
				return translate("overview.activity.thread_closed", { who });
			case "overview_updated":
				return overviewUpdatedText(who, entry);
			default:
				// A type a newer hub adds: its own words, as they came.
				return entry.title;
		}
	})();
	return {
		key: `${entry.type}/${entry.subjectId}/${entry.at}`,
		text,
		time: formatDateTime(entry.at),
		messageId: entry.type === "reference_linked" ? entry.subjectId : null,
	};
}

/**
 * The thread panel's sections from the hub's overview (#390), in the order they show: the Summary (the Overview's own fields, #548), the progress of its topics (#278), agents at work, what the thread waits on, pull requests and issues, participants and the activity. An empty section says what is missing; "show more" appears while the hub has more
 * activity and the API may be asked for it.
 */
export function toThreadOverviewViewModel(
	overview: ThreadOverview | undefined,
	ctx: OverviewContext,
): ThreadOverviewViewModel {
	const agents = overview
		? toActivityLines(overview.agents, { myMessageIds: ctx.myMessageIds, now: ctx.now }).map(
				(line) => ({
					id: line.id,
					kind: line.kind,
					text: line.text,
					note: line.note,
					queued: line.queued,
					copyTail:
						ctx.threadId !== undefined
							? (ctx.tails?.ofThread(ctx.threadId, line.id) ?? null)
							: null,
				}),
			)
		: [];
	const waiting = overview?.waitingOn.map(waitingRow) ?? [];
	const references = overview?.references.map(referenceRow) ?? [];
	const participants = overview?.participants.map(personRow) ?? [];
	const activity = overview?.activity.items.map(activityRow) ?? [];
	const decisionTotal = overview ? decisionCount(overview.overview) : 0;
	return {
		canAddSomeone: ctx.canAddSomeone,
		summary: summaryOf(overview, ctx),
		decisions: {
			...section("decisions", decisionTotal, ctx),
			card: overview && decisionTotal > 0 ? decisionsCard(overview.overview, ctx.now) : null,
		},
		progress: {
			...section("progress", overview?.topics.items.length ?? 0, ctx),
			progress: overview && overview.topics.items.length > 0 ? progressOf(overview.topics) : null,
		},
		status: overview ? "ready" : ctx.load === "failed" ? "failed" : "loading",
		agents: { ...section("agents", agents.length, ctx), rows: agents },
		waiting: { ...section("waiting", waiting.length, ctx), rows: waiting },
		references: { ...section("references", references.length, ctx), rows: references },
		participants: { ...section("participants", participants.length, ctx), rows: participants },
		activity: {
			...section("activity", activity.length, ctx),
			rows: activity,
			showMore:
				overview?.activity.more && ctx.activityLimit < ACTIVITY_MAX
					? translate("overview.activity.showMore")
					: null,
		},
	};
}
