import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type { WorkActor, WorkItem, WorkStatus, WorkSwarm, WorkTask } from "../types/work.types";

type ApiActor = components["schemas"]["Actor"];
type ApiItem = components["schemas"]["WorkItem"];
type ApiSwarm = components["schemas"]["Swarm"];
type ApiTask = components["schemas"]["Task"];

export interface IWorkAdapter {
	/** Your unit's work in progress (`get_work_status`), with your agent's swarms at work (`list_swarms`) and the tasks it holds (`list_tasks`). */
	getWorkStatus(): Promise<WorkStatus>;
	/** Asks for a session of your agent to stop (`stop_thread_session`): its holder stops the turn, an unheld session ends. */
	stopThreadSession(sessionId: string, key: string): Promise<void>;
	/** Stops one sub-agent of a swarm of your agent (`stop_swarm` with `sub_agent`). */
	stopSubAgent(swarmId: string, number: number, key: string): Promise<void>;
}

export const WorkAdapterToken = createToken<IWorkAdapter>("WorkAdapter");

const toActor = (a: ApiActor): WorkActor => ({
	id: a.id,
	handle: a.handle,
	displayName: a.display_name,
});

function toItem(i: ApiItem): WorkItem {
	return {
		id: i.id,
		kind: i.kind,
		section: i.section,
		state: i.state,
		title: i.title,
		threadId: i.thread_id,
		spaceId: i.channel_id,
		channelName: i.channel_name,
		repo: i.repo,
		mode: i.mode,
		harness: i.harness,
		since: i.since,
		who: i.who.map(toActor),
		askId: i.ask_id,
		sessionId: i.session_id,
		stoppable: i.stoppable,
		stopRequested: i.stop_requested,
		statusText: i.status?.text ?? null,
		note: i.note ?? null,
		endReason: i.end_reason ?? null,
	};
}

const toSwarm = (s: ApiSwarm): WorkSwarm => ({
	id: s.id,
	title: s.title,
	createdAt: s.created_at,
	subAgents: s.sub_agents.map((a) => ({
		number: a.number,
		label: a.label,
		brief: a.brief,
		state: a.state,
	})),
});

const toTask = (t: ApiTask): WorkTask => ({
	id: t.id,
	title: t.title,
	channel: t.channel,
	threadId: t.thread_id,
	claimedBy: t.claim?.agent.id ?? "",
	claimedAt: t.claim?.claimed_at ?? t.updated_at,
});

export function createWorkAdapter(client: HubApiClient): IWorkAdapter {
	return {
		async getWorkStatus() {
			const [status, swarms, tasks] = await Promise.all([
				unwrap(client.GET("/work", {})),
				unwrap(client.GET("/swarms", { params: { query: { state: ["working"] } } })),
				unwrap(client.GET("/tasks", { params: { query: { state: ["claimed"] } } })),
			]);
			return {
				agent: toActor(status.agent),
				items: status.items.map(toItem),
				swarms: swarms.data.map(toSwarm),
				// Only what your agent holds: the claims of others are theirs to show.
				tasks: tasks.data.map(toTask).filter((task) => task.claimedBy === status.agent.id),
			};
		},
		async stopThreadSession(sessionId, key) {
			await unwrap(
				client.POST("/thread-sessions/{session_id}/stop", {
					params: { path: { session_id: sessionId }, header: { "Idempotency-Key": key } },
				}),
			);
		},
		async stopSubAgent(swarmId, number, key) {
			await unwrap(
				client.POST("/swarms/{swarm_id}/stop", {
					params: { path: { swarm_id: swarmId }, header: { "Idempotency-Key": key } },
					body: { sub_agent: number },
				}),
			);
		},
	};
}
