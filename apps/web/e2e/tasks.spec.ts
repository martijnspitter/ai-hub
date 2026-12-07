// Tasks (#174, ADR-0010): the state of the task a thread is, kept current by task events.
import { expect, test } from "@playwright/test";
import type { components } from "../src/shared/api/schema.gen";
import {
	anna,
	bob,
	channel,
	hubEvent,
	message,
	mockAgentPresence,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockTasks,
	mockThread,
	thread,
} from "./hub-mocks";

type Task = components["schemas"]["Task"];

const dev = channel("dev", "Building the hub with the hub");
const root = message("msg_one", "msg_one", anna, "Add the retry column.", "2026-12-01T10:05:00Z");

const bobsAgent = {
	type: "agent",
	id: "agt_bob",
	handle: "bob/agent",
	display_name: "Bob's agent",
	on_behalf_of: bob,
} as const;

const base: Task = {
	id: "tsk_1",
	thread_id: "msg_one",
	channel: "dev",
	title: "Add the retry column",
	state: "open",
	ready: true,
	labels: {},
	depends_on: [],
	refs: [],
	created_by: anna,
	evidence: [],
	created_at: "2026-12-01T10:05:00Z",
	updated_at: "2026-12-01T10:05:00Z",
};
test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockAgentPresence(page, () => "idle");
});

test("a thread that is a task shows its state, and follows task events", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	let current: Task = base;
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 0, "2026-12-01T10:05:00Z")]);
	await mockThread(page, thread(root, 0, "2026-12-01T10:05:00Z"), [root]);
	await mockTasks(page, () => [current]);

	await page.goto("/channels/dev/threads/msg_one");
	const panel = page.getByRole("region", { name: "Thread" });
	await expect(panel.getByText("open · ready")).toBeVisible();

	// Bob's agent claims it: the event says so, and the state is read again.
	current = {
		...base,
		state: "claimed",
		ready: false,
		claim: {
			agent: bobsAgent,
			claimed_at: "2026-12-01T10:06:00Z",
			lease_expires_at: "2026-12-01T10:21:00Z",
		},
	};
	stream.publish(
		hubEvent(1, "task.claimed", "task:tsk_1", {
			task_id: "tsk_1",
			agent_id: "agt_bob",
			lease_expires_at: "2026-12-01T10:21:00Z",
		}),
	);
	await expect(panel.getByText("claimed by Bob's agent")).toBeVisible();

	current = { ...base, state: "done", ready: false, result: "Added the column." };
	stream.publish(hubAgentEvent());
	await expect(panel.getByText("done", { exact: true })).toBeVisible();
	await page.screenshot({ path: "test-results/tasks-thread.png", fullPage: true });
});

test("a thread that is not a task shows no task state", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 0, "2026-12-01T10:05:00Z")]);
	await mockThread(page, thread(root, 0, "2026-12-01T10:05:00Z"), [root]);
	await mockTasks(page, () => []);

	await page.goto("/channels/dev/threads/msg_one");
	await expect(page.getByRole("heading", { name: "Add the retry column." })).toBeVisible();
	await expect(page.getByText("Task", { exact: true })).toHaveCount(0);
});

function hubAgentEvent() {
	return hubEvent(2, "task.completed", "task:tsk_1", {
		task_id: "tsk_1",
		result: "Added the column.",
		evidence: [],
	});
}
