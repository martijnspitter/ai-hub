import { translate } from "@/core/i18n/translate";
import type { BadgeTone } from "@/shared/ui/badge";
import type {
	WorkItem,
	WorkItemViewModel,
	WorkSection,
	WorkSectionViewModel,
	WorkState,
	WorkStatus,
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

const sections = [
	{ section: "agent", title: "work.section.agent", empty: "work.section.agentEmpty" },
	{ section: "waiting_on", title: "work.section.waitingOn", empty: "work.section.waitingOnEmpty" },
	{
		section: "waiting_for_me",
		title: "work.section.waitingForMe",
		empty: "work.section.waitingForMeEmpty",
	},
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

export function workItemViewModel(item: WorkItem, now: number): WorkItemViewModel {
	return {
		id: item.id,
		title: item.title || translate("work.untitled"),
		stateLabel: translate(
			item.section === "waiting_for_me" ? "work.state.waitingOnYou" : stateLabels[item.state],
		),
		tone: tones[item.state],
		elapsed: elapsedLabel(item.since, now),
		who: whoLabel(item),
		details: [
			item.repo,
			item.mode ? translate(`work.mode.${item.mode}`) : null,
			item.harness,
		].filter((detail): detail is string => detail !== null),
		statusText: item.statusText,
		link: link(item),
		openLabel: translate(item.section === "waiting_for_me" ? "work.answer" : "work.open"),
		stopSessionId: item.stoppable ? item.sessionId : null,
	};
}

/** The overview's sections, each with its items; an empty section says so. */
export function workSectionsViewModel(status: WorkStatus, now: number): WorkSectionViewModel[] {
	return sections.map(({ section, title, empty }) => ({
		section,
		title: translate(title, { agent: status.agent.displayName }),
		empty: translate(empty, { agent: status.agent.displayName }),
		items: status.items
			.filter((item) => item.section === section)
			.map((item) => workItemViewModel(item, now)),
	}));
}
