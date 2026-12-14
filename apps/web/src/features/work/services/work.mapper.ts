import type { CommandViewData, CommandViewItem } from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";
import { type SessionTail, type SessionTailLookup, sessionTailRun } from "@/features/agent";
import { paths } from "@/shared/lib/paths";
import type { BadgeTone } from "@/shared/ui/badge";
import type {
	SubAgentState,
	WorkItem,
	WorkItemViewModel,
	WorkSection,
	WorkSectionViewModel,
	WorkSelectable,
	WorkState,
	WorkStatus,
	WorkSubAgent,
	WorkSubAgentViewModel,
	WorkSwarm,
	WorkSwarmViewModel,
	WorkThreadLink,
} from "../types/work.types";

const tones: Record<WorkState, BadgeTone> = {
	working: "accent",
	waiting_on_person: "warning",
	waiting_on_agent: "warning",
	idle: "neutral",
	done: "success",
	failed: "danger",
};

const stateLabels = {
	working: "work.state.working",
	waiting_on_person: "work.state.waitingOnPerson",
	waiting_on_agent: "work.state.waitingOnAgent",
	idle: "work.state.idle",
	done: "work.state.done",
	failed: "work.state.failed",
} as const satisfies Record<WorkState, Parameters<typeof translate>[0]>;

// "Waiting on you" comes first (#730): what you answer stays put while the sessions your answers start come and go below.
const sections = [
	{
		section: "waiting_for_me",
		title: "work.section.waitingForMe",
		empty: "work.section.waitingForMeEmpty",
	},
	{ section: "agent", title: "work.section.agent", empty: "work.section.agentEmpty" },
	{ section: "waiting_on", title: "work.section.waitingOn", empty: "work.section.waitingOnEmpty" },
	{ section: "done", title: "work.section.done", empty: "work.section.doneEmpty" },
] as const satisfies ReadonlyArray<{
	section: WorkSection;
	title: Parameters<typeof translate>[0];
	empty: Parameters<typeof translate>[0];
}>;

/** "for 5 min": since when an item is in its state. */
export function elapsedLabel(since: string, now: number): string {
	const minutes = Math.max(0, Math.floor((now - Date.parse(since)) / 60_000));
	if (minutes < 1) {
		return translate("work.elapsed.now");
	}
	if (minutes < 60) {
		return translate("work.elapsed.minutes", { count: minutes });
	}
	const hours = Math.floor(minutes / 60);
	if (hours < 48) {
		return translate("work.elapsed.hours", { count: hours });
	}
	return translate("work.elapsed.days", { count: Math.floor(hours / 24) });
}

function link(item: WorkItem): WorkThreadLink {
	return item.channelName
		? { kind: "channel", channel: item.channelName, threadId: item.threadId }
		: { kind: "direct", conversationId: item.spaceId, threadId: item.threadId };
}

/** Who an item waits on ("Bob"), or who waits on you ("from Anna's agent"); empty for none. */
function whoLabel(item: WorkItem): string {
	const names = item.who.map((actor) => actor.displayName).join(", ");
	if (names === "") {
		return "";
	}
	return translate(item.section === "waiting_for_me" ? "work.who.from" : "work.who.on", { names });
}

export function workItemViewModel(
	item: WorkItem,
	now: number,
	tail: SessionTail | null = null,
): WorkItemViewModel {
	return {
		id: item.id,
		title: item.title || translate("work.untitled"),
		stateLabel: translate(
			item.stopRequested
				? "work.state.stopping"
				: item.section === "waiting_for_me"
					? "work.state.waitingOnYou"
					: stateLabels[item.state],
		),
		tone: item.stopRequested ? "warning" : tones[item.state],
		elapsed: elapsedLabel(item.since, now),
		who: whoLabel(item),
		details: [
			item.repo,
			item.mode ? translate(`work.mode.${item.mode}`) : null,
			item.harness,
		].filter((detail): detail is string => detail !== null),
		statusText: item.statusText,
		note: item.note,
		endNote: item.endReason === "idle_timeout" ? translate("work.endReason.idleTimeout") : null,
		resumeNote: item.state === "idle" ? translate("work.idle.resumes") : null,
		link: link(item),
		openLabel: translate(item.section === "waiting_for_me" ? "work.answer" : "work.open"),
		usageSessionId: item.kind === "session" ? item.sessionId : null,
		stopSessionId: item.stoppable && !item.stopRequested ? item.sessionId : null,
		copyTail: tail
			? {
					sessionId: tail.sessionId,
					runnerName: tail.runnerName ?? "",
					viewers: tail.viewers,
					label: tail.label,
					actedNote: tail.actedNote,
				}
			: null,
	};
}

/** An idle session: between turns, resumable by the thread's next message. The view folds those away (#286). */
const isIdleSession = (item: WorkItem) => item.kind === "session" && item.state === "idle";

/** The overview's sections, each with its items; an empty section says so. */
export function workSectionsViewModel(
	status: WorkStatus,
	now: number,
	tails?: SessionTailLookup,
): WorkSectionViewModel[] {
	// Only sessions of your own agent can copy their terminal command (#413): `status.agent` is the agent they belong to.
	const view = (item: WorkItem) =>
		workItemViewModel(
			item,
			now,
			item.kind === "session" && item.sessionId
				? (tails?.ofSession(item.sessionId, status.agent.id) ?? null)
				: null,
		);
	return sections.map(({ section, title, empty }) => ({
		section,
		title: translate(title, { agent: status.agent.displayName }),
		empty: translate(empty, { agent: status.agent.displayName }),
		items: status.items
			.filter((item) => item.section === section && !isIdleSession(item))
			.map(view),
		idleItems: status.items
			.filter((item) => item.section === section && isIdleSession(item))
			.map(view),
		idleTitle: translate("work.idle.title", {
			count: status.items.filter((item) => item.section === section && isIdleSession(item)).length,
		}),
	}));
}

const subAgentTones: Record<SubAgentState, BadgeTone> = {
	requested: "neutral",
	running: "accent",
	stopping: "warning",
	done: "success",
	failed: "danger",
	stopped: "neutral",
};

const subAgentLabels = {
	requested: "work.subAgent.requested",
	running: "work.subAgent.running",
	stopping: "work.subAgent.stopping",
	done: "work.subAgent.done",
	failed: "work.subAgent.failed",
	stopped: "work.subAgent.stopped",
} as const satisfies Record<SubAgentState, Parameters<typeof translate>[0]>;

/** A sub-agent at work or waiting for a runner; the others ended or are already stopping. */
const atWork = (state: SubAgentState) => state === "requested" || state === "running";

function subAgentViewModel(swarm: WorkSwarm, sub: WorkSubAgent): WorkSubAgentViewModel {
	return {
		key: `${swarm.id}/${sub.number}`,
		label: sub.label,
		brief: sub.brief,
		stateLabel: translate(subAgentLabels[sub.state]),
		tone: subAgentTones[sub.state],
		stop: atWork(sub.state) ? { swarmId: swarm.id, number: sub.number } : null,
	};
}

/** The swarms your agent leads that are at work, newest first as the hub sends them. */
export function workSwarmsViewModel(status: WorkStatus, now: number): WorkSwarmViewModel[] {
	return status.swarms.map((swarm) => ({
		id: swarm.id,
		title: swarm.title,
		elapsed: elapsedLabel(swarm.createdAt, now),
		summary: translate("work.swarm.summary", {
			working: swarm.subAgents.filter((sub) => atWork(sub.state)).length,
			total: swarm.subAgents.length,
		}),
		subAgents: swarm.subAgents.map((sub) => subAgentViewModel(swarm, sub)),
	}));
}

/** Where a work item's thread opens. */
function threadLinkPath(link: WorkThreadLink): string {
	return link.kind === "channel"
		? paths.channelThread(link.channel, link.threadId)
		: paths.conversationThread(link.conversationId, link.threadId);
}

/**
 * The sections shown above the swarms (#730): "Waiting on you", so what you answer never moves while sessions and
 * sub-agents come and go; the others are shown below the swarms.
 */
export function splitWorkSections(sections: readonly WorkSectionViewModel[]): {
	readonly first: readonly WorkSectionViewModel[];
	readonly rest: readonly WorkSectionViewModel[];
} {
	return {
		first: sections.filter((s) => s.section === "waiting_for_me"),
		rest: sections.filter((s) => s.section !== "waiting_for_me"),
	};
}

/**
 * The page's one list, in the order it is shown (the first sections' items, swarms' sub-agents, the other sections'
 * items): what `j`/`k` move through, where `enter` goes and the contexts of the item's own actions (stop a sub-agent,
 * stop a session).
 */
export function toWorkSelectables(
	swarms: readonly WorkSwarmViewModel[],
	sections: readonly WorkSectionViewModel[],
): WorkSelectable[] {
	const { first, rest } = splitWorkSections(sections);
	return [
		...first.flatMap(sectionSelectables),
		...swarms.flatMap((swarm) =>
			swarm.subAgents.map(
				(sub): WorkSelectable =>
					sub.stop
						? {
								id: sub.key,
								openPath: paths.swarm(swarm.id),
								itemContexts: ["sub-agent"],
								itemData: { swarmId: sub.stop.swarmId, number: String(sub.stop.number) },
							}
						: { id: sub.key, openPath: paths.swarm(swarm.id), itemContexts: [], itemData: {} },
			),
		),
		...rest.flatMap(sectionSelectables),
	];
}

function sectionSelectables(section: WorkSectionViewModel): WorkSelectable[] {
	return section.items.map(
		(item): WorkSelectable => ({
			id: item.id,
			openPath: threadLinkPath(item.link),
			itemContexts: [
				...(item.stopSessionId ? ["work-session"] : []),
				...(item.copyTail ? ["own-session"] : []),
			],
			itemData: {
				...(item.stopSessionId ? { sessionId: item.stopSessionId } : {}),
				...(item.copyTail
					? sessionTailRun(item.copyTail.sessionId, item.copyTail.runnerName, item.copyTail.viewers)
							.data
					: {}),
			},
		}),
	);
}

/** How many live swarms the sidebar lists before "n more" (docs/design/05, section 5A). */
const navSwarmLimit = 3;

export interface SwarmNavViewModel {
	readonly id: string;
	readonly title: string;
}

/** The live swarms the sidebar lists: the first three, and how many more there are. */
export function swarmNavViewModel(swarms: readonly WorkSwarm[]): {
	readonly shown: SwarmNavViewModel[];
	readonly more: number;
	readonly total: number;
} {
	return {
		shown: swarms.slice(0, navSwarmLimit).map((swarm) => ({ id: swarm.id, title: swarm.title })),
		more: Math.max(swarms.length - navSwarmLimit, 0),
		total: swarms.length,
	};
}

/** What a view of stoppable work (`work.sessionsToStop`, `work.subAgentsToStop`) is waiting for. */
export type StopViewState = "loading" | "ready" | "failed";

/**
 * The items of the `work.sessionsToStop` view (#450): the open sessions of your agent that may be stopped (not one
 * already stopping), hint = harness, state and age. `↵` asks to confirm, `⌘K` opens the thread.
 */
export function toSessionsToStopViewData(
	status: WorkStatus | null,
	state: StopViewState,
	now: number,
): CommandViewData {
	if (!status) {
		return { state: state === "ready" ? "loading" : state, items: [] };
	}
	const items = status.items
		.filter((item) => item.kind === "session" && item.stoppable && !item.stopRequested)
		.flatMap((item): CommandViewItem[] => {
			if (!item.sessionId) {
				return [];
			}
			const vm = workItemViewModel(item, now);
			return [
				{
					id: item.sessionId,
					label: vm.title,
					hint: [item.harness, vm.stateLabel, vm.elapsed]
						.filter((part): part is string => !!part)
						.join(" · "),
					actions: {
						primary: {
							actionId: "session.confirmStop",
							data: { sessionId: item.sessionId, label: vm.title },
							label: "actions.session.confirmStop",
						},
						more: [
							{
								actionId: "nav.open",
								data: { path: threadLinkPath(vm.link) },
								label: "actions.stop.openThread",
							},
						],
					},
					detail: {
						thread: vm.title,
						channel: item.channelName ? `#${item.channelName}` : "",
						repo: item.repo ?? "",
						state: `${vm.stateLabel} ${vm.elapsed}`,
						status: item.statusText ?? "",
						note: item.note ?? "",
					},
				},
			];
		});
	return { state: "ready", items };
}

/**
 * The items of the `work.subAgentsToStop` view (#450): the sub-agents of your swarms that are at work or waiting for a
 * runner, hint = swarm, state and age. `↵` asks to confirm, `⌘K` opens the swarm.
 */
export function toSubAgentsToStopViewData(
	status: WorkStatus | null,
	state: StopViewState,
	now: number,
): CommandViewData {
	if (!status) {
		return { state: state === "ready" ? "loading" : state, items: [] };
	}
	const items = status.swarms.flatMap((swarm) =>
		swarm.subAgents
			.map((sub) => ({ sub, vm: subAgentViewModel(swarm, sub) }))
			.filter(({ vm }) => vm.stop !== null)
			.map(
				({ sub, vm }): CommandViewItem => ({
					id: vm.key,
					label: sub.label,
					hint: [swarm.title, vm.stateLabel, elapsedLabel(swarm.createdAt, now)].join(" · "),
					actions: {
						primary: {
							actionId: "subAgent.confirmStop",
							data: { swarmId: swarm.id, number: String(sub.number), label: sub.label },
							label: "actions.subAgent.confirmStop",
						},
						more: [
							{
								actionId: "nav.open",
								data: { path: paths.swarm(swarm.id) },
								label: "actions.stop.openSwarm",
							},
						],
					},
					detail: { swarm: swarm.title, brief: sub.brief, state: vm.stateLabel },
				}),
			),
	);
	return { state: "ready", items };
}
