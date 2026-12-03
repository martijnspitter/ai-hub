import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { Task } from "../../types/tasks.types";
import { selectTaskChanges, selectTasks, tasksLoaded, tasksReducer } from "../tasks.slice";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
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

function event(type: string): HubEvent {
	return {
		seq: 1,
		id: "evt_1",
		type,
		occurred_at: "2026-12-01T10:00:00Z",
		actor: anna,
		subject: "task:tsk_1",
		payload: { task_id: "tsk_1" },
	};
}

const init = tasksReducer(undefined, { type: "@@init" });
const root = (tasks: typeof init) => ({ tasks });

describe("tasks slice", () => {
	it("keeps the tasks it read, newest read winning", () => {
		const s = tasksReducer(
			tasksReducer(init, tasksLoaded([task])),
			tasksLoaded([{ ...task, state: "claimed", ready: false, claimedBy: "Bob's agent" }]),
		);
		expect(selectTasks(root(s))).toEqual({
			tsk_1: { ...task, state: "claimed", ready: false, claimedBy: "Bob's agent" },
		});
	});

	it("counts task events as changes, and only those", () => {
		let s = tasksReducer(init, eventsReceived([event("task.claimed"), event("task.completed")]));
		expect(selectTaskChanges(root(s))).toBe(1);
		s = tasksReducer(s, eventsReceived([event("message.posted")]));
		expect(selectTaskChanges(root(s))).toBe(1);
	});

	it("forgets everything when signed out", () => {
		const s = tasksReducer(tasksReducer(init, tasksLoaded([task])), signedOut());
		expect(selectTasks(root(s))).toEqual({});
	});
});
