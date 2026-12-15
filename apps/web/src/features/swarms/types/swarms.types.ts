import type { components } from "@/shared/api/schema.gen";
import type { BadgeTone } from "@/shared/ui/badge";

export type SubAgentState = components["schemas"]["SubAgentState"];

/** One message of a swarm channel: read-only here, only the swarm writes there. */
export interface SwarmMessage {
	readonly id: string;
	readonly authorName: string;
	readonly body: string;
	readonly createdAt: string;
	readonly deleted: boolean;
}

interface SwarmSubAgent {
	readonly number: number;
	readonly label: string;
	readonly threadId: string;
	readonly brief: string;
	readonly state: SubAgentState;
	readonly reason: string | null;
}

export interface Swarm {
	readonly id: string;
	readonly title: string;
	readonly working: boolean;
	readonly subAgents: SwarmSubAgent[];
}

/** Your agent's swarms as the list shows them. */
export interface SwarmList {
	readonly live: Swarm[];
	readonly archived: Swarm[];
}

/** A swarm and the threads of its channel, one per sub-agent, as last read. */
export interface SwarmChannel {
	readonly swarm: Swarm;
	readonly threads: Record<string, SwarmMessage[]>;
}

/** How many sub-agents may be at work at once until the owner chooses a number (#770); the hub's default, no hub limit above it. */
export const DEFAULT_MAX_SUB_AGENTS = 4;

/** How your agent's swarms run (`get_swarm_settings`); an empty model is "not set". */
export interface SwarmSettings {
	readonly model: string;
	readonly subAgentModel: string;
	/** What the owner's setting allows: at least 1, no upper bound (#770). */
	readonly maxSubAgents: number;
}

/** What is typed into the settings form; fields not touched are absent. */
export interface SwarmSettingsDraft {
	readonly model?: string;
	readonly subAgentModel?: string;
	/** As typed: a whole number of 1 or more. */
	readonly maxSubAgents?: string;
}

/** What the owner saves: the fields that changed. */
export interface SwarmSettingsChange {
	readonly model?: string;
	readonly subAgentModel?: string;
	readonly maxSubAgents?: number;
}

interface SwarmMessageViewModel {
	readonly id: string;
	readonly author: string;
	readonly when: string;
	readonly body: string;
	/** The brief of a sub-agent's thread (its root message) when it has more than one line: the first line, the rest folded (#219). */
	readonly brief: { readonly firstLine: string } | null;
}

export interface SwarmSubAgentViewModel {
	readonly key: string;
	readonly label: string;
	readonly brief: string;
	readonly stateLabel: string;
	readonly tone: BadgeTone;
	readonly reason: string | null;
	readonly messages: readonly SwarmMessageViewModel[];
}

/** The swarms list's tabs (`/swarms?tab=`): the ones at work, or the archived ones. */
export type SwarmListTab = "live" | "archived";
