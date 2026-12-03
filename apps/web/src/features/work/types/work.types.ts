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
	/** A session of your agent that no process holds: you may stop it. */
	readonly stoppable: boolean;
	/** The latest status card of the thread, as text. */
	readonly statusText: string | null;
}

/** Your unit's work in progress, grouped by section in the order the hub sends it. */
export interface WorkStatus {
	readonly agent: WorkActor;
	readonly items: WorkItem[];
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
	readonly link: WorkThreadLink;
	/** What opening it is called: answering for what waits on you. */
	readonly openLabel: string;
	/** The session you may stop, when you may. */
	readonly stopSessionId: string | null;
}

export interface WorkSectionViewModel {
	readonly section: WorkSection;
	readonly title: string;
	readonly empty: string;
	readonly items: readonly WorkItemViewModel[];
}
