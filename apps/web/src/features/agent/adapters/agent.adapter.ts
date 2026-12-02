import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { AgentPresence, AgentSession, Runner } from "../types/agent.types";

export interface IAgentAdapter {
	/** An agent's presence (`get_agent_presence`). */
	getAgentPresence(agentId: string): Promise<AgentPresence>;
	/** Your agent's runners (`list_runners`, all pages). */
	listRunners(): Promise<Runner[]>;
	/** Your agent's thread sessions in every state, newest first (`list_thread_sessions`, the first page). */
	listThreadSessions(): Promise<AgentSession[]>;
}

export const AgentAdapterToken = createToken<IAgentAdapter>("AgentAdapter");

const PAGE = 200;
const SESSIONS = 100;

export function createAgentAdapter(client: HubApiClient): IAgentAdapter {
	return {
		async getAgentPresence(agentId) {
			const p = await unwrap(
				client.GET("/agents/{agent_id}/presence", { params: { path: { agent_id: agentId } } }),
			);
			return { agentId: p.agent_id, presence: p.presence, since: p.since };
		},
		async listRunners() {
			const out: Runner[] = [];
			let after: string | undefined;
			do {
				const page = await unwrap(
					client.GET("/runners", {
						params: { query: { limit: PAGE, ...(after ? { after } : {}) } },
					}),
				);
				out.push(
					...page.data.map((r) => ({
						id: r.id,
						name: r.name,
						presence: r.presence,
						presenceChangedAt: r.presence_changed_at,
						harnesses: r.harnesses,
						repos: r.repos,
					})),
				);
				after = page.next_cursor ?? undefined;
			} while (after);
			return out;
		},
		async listThreadSessions() {
			const page = await unwrap(
				client.GET("/thread-sessions", {
					params: {
						query: {
							limit: SESSIONS,
							state: ["starting", "working", "waiting", "idle", "ended"],
						},
					},
				}),
			);
			return page.data.map((s) => ({
				id: s.id,
				threadId: s.thread_id,
				harness: s.harness,
				mode: s.mode,
				state: s.state,
				holder: s.holder,
				heldUntil: s.held_until,
				repo: s.repo,
				createdAt: s.created_at,
				updatedAt: s.updated_at,
			}));
		},
	};
}
