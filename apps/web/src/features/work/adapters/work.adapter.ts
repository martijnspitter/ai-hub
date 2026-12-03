import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type { WorkActor, WorkItem, WorkStatus } from "../types/work.types";

type ApiActor = components["schemas"]["Actor"];
type ApiItem = components["schemas"]["WorkItem"];

export interface IWorkAdapter {
	/** Your unit's work in progress (`get_work_status`). */
	getWorkStatus(): Promise<WorkStatus>;
	/** Ends a session of your agent that no process holds (`release_thread_session`, `ended`). */
	releaseThreadSession(sessionId: string, key: string): Promise<void>;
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
		statusText: i.status?.text ?? null,
	};
}

export function createWorkAdapter(client: HubApiClient): IWorkAdapter {
	return {
		async getWorkStatus() {
			const status = await unwrap(client.GET("/work", {}));
			return { agent: toActor(status.agent), items: status.items.map(toItem) };
		},
		async releaseThreadSession(sessionId, key) {
			await unwrap(
				client.POST("/thread-sessions/{session_id}/release", {
					params: { path: { session_id: sessionId }, header: { "Idempotency-Key": key } },
					body: { state: "ended" },
				}),
			);
		},
	};
}
