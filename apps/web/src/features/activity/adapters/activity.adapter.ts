import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type { AgentActivity, ThreadActivitySnapshot } from "../types/activity.types";

type ApiAgentActivity = components["schemas"]["AgentActivity"];

export interface IActivityAdapter {
	/** What agents are doing in a thread now (`get_thread_activity`). */
	getThreadActivity(threadId: string): Promise<ThreadActivitySnapshot>;
}

export const ActivityAdapterToken = createToken<IActivityAdapter>("ActivityAdapter");

function toActivity(a: ApiAgentActivity): AgentActivity {
	return {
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
	};
}

export function createActivityAdapter(client: HubApiClient): IActivityAdapter {
	return {
		async getThreadActivity(threadId) {
			const out = await unwrap(
				client.GET("/threads/{thread_id}/activity", { params: { path: { thread_id: threadId } } }),
			);
			return { threadId: out.thread_id, agents: out.agents.map(toActivity) };
		},
	};
}
