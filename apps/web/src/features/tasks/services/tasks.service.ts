import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ListTasksCommand } from "../commands/list-tasks.command";
import type { Task, TaskFilter } from "../types/tasks.types";

export interface ITasksService {
	/** Reads the tasks of a channel, or the task of a thread. */
	loadTasks(filter: TaskFilter): Promise<CommandResult<Task[]>>;
}

export const TasksServiceToken = createToken<ITasksService>("TasksService");

export class TasksService implements ITasksService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadTasks(filter: TaskFilter): Promise<CommandResult<Task[]>> {
		return this.#bus.execute(ListTasksCommand(filter));
	}
}
