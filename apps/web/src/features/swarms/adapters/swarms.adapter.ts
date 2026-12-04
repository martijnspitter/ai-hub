import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type {
	Swarm,
	SwarmChannel,
	SwarmList,
	SwarmMessage,
	SwarmSettings,
	SwarmSettingsChange,
} from "../types/swarms.types";

type ApiSwarm = components["schemas"]["Swarm"];
type ApiMessage = components["schemas"]["Message"];
type ApiSettings = components["schemas"]["SwarmSettings"];

export interface ISwarmsAdapter {
	/** A swarm of your agent with the messages of each sub-agent's thread in its channel (`get_swarm`, `get_thread`). */
	getSwarmChannel(swarmId: string): Promise<SwarmChannel>;
	/** Your agent's swarms, the live ones and the archived (stopped) ones (`list_swarms`, newest first). */
	listSwarms(): Promise<SwarmList>;
	/** How your agent's swarms run (`get_swarm_settings`). */
	getSettings(): Promise<SwarmSettings>;
	/** Changes them (`set_swarm_settings`, owner-only). */
	setSettings(change: SwarmSettingsChange, key: string): Promise<void>;
}

export const SwarmsAdapterToken = createToken<ISwarmsAdapter>("SwarmsAdapter");

const toSwarm = (s: ApiSwarm): Swarm => ({
	id: s.id,
	title: s.title,
	working: s.state === "working",
	subAgents: s.sub_agents.map((a) => ({
		number: a.number,
		label: a.label,
		threadId: a.thread_id,
		brief: a.brief,
		state: a.state,
		reason: a.reason,
	})),
});

const toMessage = (m: ApiMessage): SwarmMessage => ({
	id: m.id,
	authorName: m.author.display_name,
	body: m.body,
	createdAt: m.created_at,
	deleted: m.deleted_at !== undefined,
});

const toSettings = (s: ApiSettings): SwarmSettings => ({
	model: s.model,
	subAgentModel: s.sub_agent_model,
	maxSubAgents: s.max_sub_agents,
	hubMaxSubAgents: s.hub_max_sub_agents,
});

export function createSwarmsAdapter(client: HubApiClient): ISwarmsAdapter {
	return {
		async getSwarmChannel(swarmId) {
			const swarm = toSwarm(
				await unwrap(client.GET("/swarms/{swarm_id}", { params: { path: { swarm_id: swarmId } } })),
			);
			const threads = await Promise.all(
				swarm.subAgents.map(async (sub) => {
					const thread = await unwrap(
						client.GET("/threads/{thread_id}", { params: { path: { thread_id: sub.threadId } } }),
					);
					return [sub.threadId, thread.messages.map(toMessage)] as const;
				}),
			);
			return { swarm, threads: Object.fromEntries(threads) };
		},
		async listSwarms() {
			const [live, archived] = await Promise.all([
				unwrap(client.GET("/swarms", { params: { query: { state: ["working"] } } })),
				unwrap(client.GET("/swarms", { params: { query: { state: ["stopped"] } } })),
			]);
			return { live: live.data.map(toSwarm), archived: archived.data.map(toSwarm) };
		},
		async getSettings() {
			return toSettings(await unwrap(client.GET("/me/agent/swarm-settings", {})));
		},
		async setSettings(change, key) {
			await unwrap(
				client.POST("/me/agent/swarm-settings", {
					params: { header: { "Idempotency-Key": key } },
					body: {
						...(change.model !== undefined ? { model: change.model } : {}),
						...(change.subAgentModel !== undefined
							? { sub_agent_model: change.subAgentModel }
							: {}),
						...(change.maxSubAgents !== undefined ? { max_sub_agents: change.maxSubAgents } : {}),
					},
				}),
			);
		},
	};
}
