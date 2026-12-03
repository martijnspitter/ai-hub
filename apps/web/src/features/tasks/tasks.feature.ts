import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { createTasksAdapter, TasksAdapterToken } from "./adapters/tasks.adapter";
import { createListTasksHandler, ListTasksCommand } from "./commands/list-tasks.command";
import { TasksService, TasksServiceToken } from "./services/tasks.service";

/** Wires the tasks feature (a channel's task list, a thread's task state) into the app container and bus. */
export function registerTasksFeature(container: Container, bus: CommandBus): void {
	container
		.register(TasksAdapterToken, (c) => createTasksAdapter(c.resolve(HubApiClientToken)))
		.register(TasksServiceToken, (c) => new TasksService(c.resolve(CommandBusToken)));
	bus.register(ListTasksCommand, createListTasksHandler(container.resolve(TasksAdapterToken)));
}
