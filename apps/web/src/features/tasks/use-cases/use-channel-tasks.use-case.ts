import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useTaskChangesRepository, useTasksRepository } from "../repositories/use-tasks.repository";
import { channelTasks, taskViewModel } from "../services/tasks.mapper";
import { TasksServiceToken } from "../services/tasks.service";

/** A channel's tasks (ADR-0010), oldest first. Read when the page opens and again after every task event. */
export function useChannelTasks(channel: string) {
	const service = useInjected(TasksServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const tasks = useTasksRepository();
	const changes = useTaskChangesRepository();
	const load = useLoadStatusRepository(scope, "tasks");
	const list = channelTasks(tasks, channel);

	// biome-ignore lint/correctness/useExhaustiveDependencies: a task event (changes) reads the tasks again
	useEffect(() => {
		void scopes.track(scope, "tasks", () => service.loadTasks({ channel }));
	}, [scopes, scope, service, channel, changes]);

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	return {
		viewModel: {
			channel,
			status: load === "failed" && list.length === 0 ? ("failed" as const) : load,
			tasks: list.map(taskViewModel),
		},
		handlers: {
			onRetry: () => void scopes.track(scope, "tasks", () => service.loadTasks({ channel })),
		},
	};
}
