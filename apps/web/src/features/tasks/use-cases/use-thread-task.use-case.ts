import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useTaskChangesRepository, useTasksRepository } from "../repositories/use-tasks.repository";
import { taskViewModel, threadTask } from "../services/tasks.mapper";
import { TasksServiceToken } from "../services/tasks.service";

/** The task of a thread, if it is one (ADR-0010): its state next to the thread's title. Read again after task events. */
export function useThreadTask(threadId: string) {
	const service = useInjected(TasksServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const tasks = useTasksRepository();
	const changes = useTaskChangesRepository();
	const task = threadTask(tasks, threadId);

	// biome-ignore lint/correctness/useExhaustiveDependencies: a task event (changes) reads the task again
	useEffect(() => {
		void scopes.track(scope, "task", () => service.loadTasks({ threadId }));
	}, [scopes, scope, service, threadId, changes]);

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	return { viewModel: { task: task ? taskViewModel(task) : null } };
}
