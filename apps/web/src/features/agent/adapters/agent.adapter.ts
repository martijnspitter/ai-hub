import { type HubApiClient, unwrap, unwrapNoContent } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { AgentPresence, AgentSession, Runner, WakeGrant } from "../types/agent.types";

export interface IAgentAdapter {
	/** An agent's presence (`get_agent_presence`). */
	getAgentPresence(agentId: string): Promise<AgentPresence>;
	/** Your agent's runners (`list_runners`, all pages). */
	listRunners(): Promise<Runner[]>;
	/** Your agent's thread sessions in every state, newest first (`list_thread_sessions`, the first page). */
	listThreadSessions(): Promise<AgentSession[]>;
	/** Your thread grants that still count, newest first (`list_wake_grants`, all pages). */
	listWakeGrants(): Promise<WakeGrant[]>;
	/** Revokes one of your thread grants (`revoke_wake_grant`). */
	revokeWakeGrant(grantId: string): Promise<void>;
	/** Asks the runner that ran a session to open its live view (`open_session_view`); the answer comes on the stream. */
	openSessionView(sessionId: string, key: string): Promise<void>;
	/** Turns a runner's keep-awake setting on or off (`set_runner_settings`). */
	setRunnerKeepAwake(runnerId: string, keepAwake: boolean, key: string): Promise<void>;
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
						canServe: r.can_serve,
						managedClonesBytes: r.managed_clones_bytes,
						isolation: { name: r.isolation.name, version: r.isolation.version ?? "" },
						keepAwake: r.keep_awake,
						keepingAwake: r.keeping_awake,
						canOpenViews: r.can_open_views,
						version: r.setup.version,
						healthy: r.health.ok,
						checks: r.health.checks,
						lastSeenAt: r.last_seen_at,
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
				agentId: s.agent.id,
				runnerId: s.runner_id,
				threadId: s.thread_id,
				harness: s.harness,
				mode: s.mode,
				state: s.state,
				holder: s.holder,
				heldUntil: s.held_until,
				repo: s.repo,
				note: s.note ?? null,
				actedBeforeSaying: s.acted_before_saying
					? { turns: s.acted_before_saying, tool: s.acted_before_saying_tool ?? null }
					: null,
				createdAt: s.created_at,
				updatedAt: s.updated_at,
			}));
		},
		async listWakeGrants() {
			const out: WakeGrant[] = [];
			let after: string | undefined;
			do {
				const page = await unwrap(
					client.GET("/me/agent/wake-grants", {
						params: { query: { limit: PAGE, ...(after ? { after } : {}) } },
					}),
				);
				out.push(
					...page.data.map((g) => ({
						id: g.id,
						threadId: g.thread_id,
						sender: {
							id: g.sender.id,
							handle: g.sender.handle,
							displayName: g.sender.display_name,
						},
						createdAt: g.created_at,
						expiresAt: g.expires_at,
					})),
				);
				after = page.next_cursor ?? undefined;
			} while (after);
			return out;
		},
		async openSessionView(sessionId, key) {
			await unwrap(
				client.POST("/thread-sessions/{session_id}/view", {
					params: { path: { session_id: sessionId }, header: { "Idempotency-Key": key } },
				}),
			);
		},
		async setRunnerKeepAwake(runnerId, keepAwake, key) {
			await unwrap(
				client.POST("/runners/{runner_id}/settings", {
					params: { path: { runner_id: runnerId }, header: { "Idempotency-Key": key } },
					body: { keep_awake: keepAwake },
				}),
			);
		},
		revokeWakeGrant: (grantId) =>
			unwrapNoContent(
				client.DELETE("/me/agent/wake-grants/{grant_id}", {
					params: { path: { grant_id: grantId } },
				}),
			),
	};
}
