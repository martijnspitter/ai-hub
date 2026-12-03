import { describe, expect, it } from "vitest";
import type { Task } from "../../types/tasks.types";
import { channelTasks, taskViewModel, threadTask } from "../tasks.mapper";

const task: Task = {
	id: "tsk_2",
	threadId: "msg_2",
	channel: "dev",
	title: "Wire it up",
	state: "open",
	ready: true,
	dependsOn: [],
	claimedBy: null,
	leaseExpiresAt: null,
	assignee: null,
	result: null,
};

describe("taskViewModel", () => {
	it("says the state in words", () => {
		expect(taskViewModel(task)).toMatchObject({ status: "open · ready", tone: "accent" });
		expect(taskViewModel({ ...task, ready: false, dependsOn: ["tsk_1", "tsk_0"] })).toMatchObject({
			status: "open · blocked",
			dependencies: "depends on 2 tasks",
		});
		expect(
			taskViewModel({ ...task, state: "claimed", ready: false, claimedBy: "Bob's agent" }),
		).toMatchObject({ status: "claimed by Bob's agent", tone: "warning" });
		expect(taskViewModel({ ...task, state: "done", result: "Added it" })).toMatchObject({
			status: "done",
			tone: "success",
			result: "Added it",
		});
		expect(taskViewModel({ ...task, state: "failed" })).toMatchObject({ tone: "danger" });
	});

	it("names who it is meant for", () => {
		expect(taskViewModel({ ...task, assignee: "Bob's agent" }).assignee).toBe(
			"meant for Bob's agent",
		);
		expect(taskViewModel(task).assignee).toBeNull();
	});
});

describe("selecting tasks", () => {
	const all = {
		tsk_2: task,
		tsk_1: { ...task, id: "tsk_1", threadId: "msg_1", title: "First" },
		tsk_3: { ...task, id: "tsk_3", channel: "ops", threadId: "msg_3" },
	};

	it("lists a channel's tasks oldest first", () => {
		expect(channelTasks(all, "dev").map((t) => t.id)).toEqual(["tsk_1", "tsk_2"]);
	});

	it("finds the task of a thread", () => {
		expect(threadTask(all, "msg_3")?.id).toBe("tsk_3");
		expect(threadTask(all, "msg_9")).toBeNull();
	});
});
