import { useEffect, useId } from "react";
import { useListSelection } from "@/core/actions/use-list-selection";
import { useInjected } from "@/core/di/use-injected";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { paths } from "@/shared/lib/paths";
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

	const tasksList = list.map(taskViewModel);
	// `j`/`k`/`enter` through the tasks; enter opens the selected task's thread.
	const selection = useListSelection(
		scope,
		tasksList.map((task) => ({
			id: task.id,
			openPath: paths.channelThread(task.channel, task.threadId),
		})),
	);

	return {
		viewModel: {
			channel,
			selectedId: selection.selectedId,
			status: load === "failed" && list.length === 0 ? ("failed" as const) : load,
			tasks: tasksList,
		},
		handlers: {
			...selection.handlers,
			onRetry: () => void scopes.track(scope, "tasks", () => service.loadTasks({ channel })),
		},
	};
}
