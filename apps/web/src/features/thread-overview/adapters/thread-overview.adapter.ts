import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import { toOverviewReference } from "@/features/references";
import type { components } from "@/shared/api/schema.gen";
import type {
	OverviewFields,
	OverviewPerson,
	ThreadOverview,
	Topic,
	WaitingOn,
} from "../types/overview.types";

type ApiOverview = components["schemas"]["ThreadOverview"];
type ApiActor = components["schemas"]["Actor"];

export interface IThreadOverviewAdapter {
	/** Where a thread stands now (`get_thread_overview`). The panel shows no activity, so it asks for none. */
	getThreadOverview(threadId: string): Promise<ThreadOverview>;
}

export const ThreadOverviewAdapterToken =
	createToken<IThreadOverviewAdapter>("ThreadOverviewAdapter");

const person = (a: ApiActor): OverviewPerson => ({
	id: a.id,
	type: a.type,
	handle: a.handle,
	name: a.display_name,
	ownerId: a.on_behalf_of?.id ?? null,
});

const toFields = (o: ApiOverview["overview"]): OverviewFields => ({
	status: o.status,
	goal: o.goal,
});

export function toThreadOverview(o: ApiOverview): ThreadOverview {
	return {
		threadId: o.thread_id,
		state: o.state,
		agents: o.agents.map((a) => ({
			agentId: a.agent.id,
			handle: a.agent.handle,
			name: a.agent.display_name,
			ownerName: a.agent.on_behalf_of?.display_name ?? null,
			state: a.state,
			runnerOffline: a.runner_offline,
			askId: a.ask_id ?? null,
			since: a.since,
			queuedCount: a.queued_count ?? 0,
			queuedMessageIds: a.queued_message_ids ?? [],
		})),
		waitingOn: o.waiting_on.map(
			(w): WaitingOn => ({
				kind: w.kind,
				id: w.id,
				title: w.title,
				state: w.state,
				who: w.who.map(person),
				since: w.since,
			}),
		),
		references: o.references.map(toOverviewReference),
		liveEvents: o.live_events ?? null,
		participants: o.participants.map(person),
		subAgents: (o.sub_agents ?? []).map((s) => ({
			leadId: s.agent.id,
			leadName: s.agent.display_name,
			swarmId: s.swarm_id,
			number: s.number,
			label: s.label,
			state: s.state,
			since: s.since,
		})),
		overview: toFields(o.overview),
		topics: {
			counts: {
				total: o.topics.counts.total,
				done: o.topics.counts.done,
				inProgress: o.topics.counts.in_progress,
				notStarted: o.topics.counts.not_started,
				stuck: o.topics.counts.stuck,
				waiting: o.topics.counts.waiting,
			},
			items: o.topics.items.map(
				(t): Topic => ({
					kind: t.kind,
					title: t.title,
					bucket: t.bucket,
					state: t.state,
					who: t.who.map(person),
					id: t.id,
					messageId: t.message_id ?? null,
				}),
			),
		},
	};
}

export function createThreadOverviewAdapter(client: HubApiClient): IThreadOverviewAdapter {
	return {
		async getThreadOverview(threadId) {
			const out = await unwrap(
				client.GET("/threads/{thread_id}/overview", {
					params: { path: { thread_id: threadId }, query: { activity_limit: 0 } },
				}),
			);
			return toThreadOverview(out);
		},
	};
}
