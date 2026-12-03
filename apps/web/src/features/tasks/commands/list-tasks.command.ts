import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { ITasksAdapter } from "../adapters/tasks.adapter";
import { tasksLoaded } from "../store/tasks.slice";
import type { Task, TaskFilter } from "../types/tasks.types";

/** operationId `list_tasks`. */
export const ListTasksCommand = defineCommand<TaskFilter, Task[]>("list_tasks", "remote");

export function createListTasksHandler(
	adapter: ITasksAdapter,
): CommandHandler<ReturnType<typeof ListTasksCommand>> {
	return async (command, { dispatch }) => {
		const tasks = await adapter.listTasks(command.payload);
		dispatch(tasksLoaded(tasks));
		return tasks;
	};
}
