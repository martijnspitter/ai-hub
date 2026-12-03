import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type { Task, TaskFilter } from "../types/tasks.types";

type ApiTask = components["schemas"]["Task"];

export interface ITasksAdapter {
	/** Tasks matching the filter, oldest first (`list_tasks`, all pages). */
	listTasks(filter: TaskFilter): Promise<Task[]>;
}

export const TasksAdapterToken = createToken<ITasksAdapter>("TasksAdapter");

const PAGE = 200;

function toTask(t: ApiTask): Task {
	return {
		id: t.id,
		threadId: t.thread_id,
		channel: t.channel,
		title: t.title,
		state: t.state,
		ready: t.ready,
		dependsOn: t.depends_on,
		claimedBy: t.claim?.agent.display_name ?? null,
		leaseExpiresAt: t.claim?.lease_expires_at ?? null,
		assignee: t.assignee_hint?.display_name ?? null,
		result: t.result ?? null,
	};
}

export function createTasksAdapter(client: HubApiClient): ITasksAdapter {
	return {
		async listTasks(filter) {
			const out: Task[] = [];
			let after: string | undefined;
			do {
				const page = await unwrap(
					client.GET("/tasks", {
						params: {
							query: {
								limit: PAGE,
								...(filter.channel ? { channel: filter.channel } : {}),
								...(filter.threadId ? { thread_id: filter.threadId } : {}),
								...(after ? { after } : {}),
							},
						},
					}),
				);
				out.push(...page.data.map(toTask));
				after = page.next_cursor ?? undefined;
			} while (after);
			return out;
		},
	};
}
