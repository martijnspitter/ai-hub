import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { tasksLoaded } from "../../store/tasks.slice";
import type { Task, TaskFilter } from "../../types/tasks.types";
import { createListTasksHandler, ListTasksCommand } from "../list-tasks.command";

const task: Task = {
	id: "tsk_1",
	threadId: "msg_1",
	channel: "dev",
	title: "Add the column",
	state: "open",
	ready: true,
	dependsOn: [],
	claimedBy: null,
	leaseExpiresAt: null,
	assignee: null,
	result: null,
};

describe("ListTasksCommand handler", () => {
	it("is the remote list_tasks command", () => {
		expect(ListTasksCommand({ channel: "dev" })).toMatchObject({
			type: "list_tasks",
			kind: "remote",
		});
	});

	it("reads the tasks for the filter and dispatches them once", async () => {
		const dispatched: UnknownAction[] = [];
		const asked: TaskFilter[] = [];
		const handler = createListTasksHandler({
			listTasks: async (filter) => {
				asked.push(filter);
				return [task];
			},
		});
		const result = await handler(ListTasksCommand({ channel: "dev" }), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(result).toEqual([task]);
		expect(asked).toEqual([{ channel: "dev" }]);
		expect(dispatched).toEqual([tasksLoaded([task])]);
	});
});
