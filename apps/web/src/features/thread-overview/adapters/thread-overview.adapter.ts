import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type {
	ActivityEntry,
	OverviewPerson,
	OverviewReference,
	ThreadOverview,
	WaitingOn,
} from "../types/overview.types";

type ApiOverview = components["schemas"]["ThreadOverview"];
type ApiActor = components["schemas"]["Actor"];

export interface IThreadOverviewAdapter {
	/** Where a thread stands now (`get_thread_overview`), with at most `activityLimit` activity entries. */
	getThreadOverview(threadId: string, activityLimit: number): Promise<ThreadOverview>;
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
		references: o.references.map(
			(r): OverviewReference => ({
				kind: r.kind,
				repo: r.repo,
				number: r.number,
				url: r.url,
				label: r.label,
				title: r.title ?? null,
				state: r.state,
			}),
		),
		participants: o.participants.map(person),
		activity: {
			items: o.activity.items.map(
				(e): ActivityEntry => ({
					type: e.type,
					at: e.at,
					actor: e.actor ? person(e.actor) : null,
					subjectId: e.subject_id,
					title: e.title,
					state: e.state ?? null,
				}),
			),
			more: o.activity.more,
		},
	};
}

export function createThreadOverviewAdapter(client: HubApiClient): IThreadOverviewAdapter {
	return {
		async getThreadOverview(threadId, activityLimit) {
			const out = await unwrap(
				client.GET("/threads/{thread_id}/overview", {
					params: { path: { thread_id: threadId }, query: { activity_limit: activityLimit } },
				}),
			);
			return toThreadOverview(out);
		},
	};
}
