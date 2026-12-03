// Work in progress at a glance (#176): the home page shows your agent's sessions, what you wait on, who waits on you
// and what finished, and follows them live.
import { expect, test } from "@playwright/test";
import type { components } from "../src/shared/api/schema.gen";
import {
	anna,
	annasAgent,
	bob,
	channel,
	hubEvent,
	message,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	mockWorkStatus,
	thread,
} from "./hub-mocks";

type WorkItem = components["schemas"]["WorkItem"];

const base: WorkItem = {
	id: "ses_1",
	kind: "session",
	section: "agent",
	state: "working",
	title: "Fix the flaky sync test",
	thread_id: "msg_one",
	channel_id: "spc_dev",
	channel_name: "dev",
	repo: "github.com/acme/web-app",
	mode: "work",
	harness: "claude-code",
	since: new Date(Date.now() - 12 * 60_000).toISOString(),
	who: [],
	ask_id: null,
	session_id: "ses_1",
	stoppable: false,
	status: {
		type: "status",
		version: 1,
		data: { title: "Fix the flaky sync test", state: "working" },
		text: "Fix the flaky sync test: working",
	},
};
const idle: WorkItem = {
	...base,
	id: "ses_2",
	state: "idle",
	title: "Review the billing migration",
	thread_id: "msg_two",
	channel_name: "",
	channel_id: "spc_dm",
	mode: "talk",
	repo: null,
	session_id: "ses_2",
	stoppable: true,
	status: null,
};
const waitingOn: WorkItem = {
	...base,
	id: "ask_1",
	kind: "ask",
	section: "waiting_on",
	state: "waiting_on_person",
	title: "Which database should the cache use?",
	repo: null,
	mode: null,
	harness: null,
	who: [bob],
	ask_id: "ask_1",
	session_id: null,
	status: null,
};
const waitingForMe: WorkItem = {
	...waitingOn,
	id: "ask_2",
	section: "waiting_for_me",
	title: "May I merge the retry column?",
	who: [annasAgent],
	ask_id: "ask_2",
	since: new Date(Date.now() - 3 * 3_600_000).toISOString(),
};
const done: WorkItem = {
	...base,
	id: "hnd_1",
	kind: "handoff",
	section: "done",
	state: "failed",
	title: "Upgrade the linter",
	session_id: null,
	status: null,
};

test.beforeEach(async ({ page }) => {
	await mockSession(page);
	await mockServerInfo(page);
	await mockChannels(page, []);
});

test("the home page shows your work in progress by section", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockWorkStatus(page, () => [base, idle, waitingOn, waitingForMe, done]);

	await page.goto("/");

	await expect(page.getByRole("heading", { level: 1, name: "Work in progress" })).toBeVisible();
	const agent = page.getByRole("region", { name: "Anna's agent's sessions" });
	await expect(agent.getByRole("listitem")).toHaveCount(2);
	await expect(agent.getByRole("listitem").first()).toContainText("Fix the flaky sync test");
	await expect(agent.getByRole("listitem").first()).toContainText("working");
	await expect(agent.getByRole("listitem").first()).toContainText("for 12 min");
	await expect(agent.getByRole("listitem").first()).toContainText(
		"github.com/acme/web-app · work mode · claude-code",
	);
	await expect(agent.getByRole("listitem").first()).toContainText(
		"Status: Fix the flaky sync test: working",
	);
	await expect(agent.getByRole("button", { name: "Stop session" })).toHaveCount(1);

	const waiting = page.getByRole("region", { name: "Waiting on", exact: true });
	await expect(waiting).toContainText("Which database should the cache use?");
	await expect(waiting).toContainText("waiting on a person");
	await expect(waiting).toContainText("Waiting on Bob");

	const forMe = page.getByRole("region", { name: "Waiting on you" });
	await expect(forMe).toContainText("May I merge the retry column?");
	await expect(forMe).toContainText("for 3 h");
	await expect(forMe).toContainText("From Anna's agent");
	await expect(forMe.getByRole("link", { name: "Answer" })).toBeVisible();

	const lately = page.getByRole("region", { name: "Done lately" });
	await expect(lately).toContainText("Upgrade the linter");
	await expect(lately).toContainText("failed");
	await page.screenshot({ path: "test-results/work-home.png", fullPage: true });
});

test("an empty home says what is empty", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockWorkStatus(page, () => []);

	await page.goto("/");

	await expect(page.getByText("Anna's agent has no session at work.")).toBeVisible();
	await expect(page.getByText("Nobody waits on you.")).toBeVisible();
	await expect(page.getByText("You and your agent wait on nobody.")).toBeVisible();
});

test("the work follows sessions and asks live", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	let items: WorkItem[] = [base];
	const reads = await mockWorkStatus(page, () => items);

	await page.goto("/");
	const forMe = page.getByRole("region", { name: "Waiting on you" });
	await expect(forMe).toContainText("Nobody waits on you.");
	const before = reads.count;

	items = [base, waitingForMe];
	stream.publish(hubEvent(10, "ask.created", "ask:ask_2", { ask_id: "ask_2" }));
	await expect(forMe).toContainText("May I merge the retry column?");
	expect(reads.count).toBeGreaterThan(before);

	items = [{ ...base, state: "idle", stoppable: true }];
	stream.publish(
		hubEvent(11, "thread_session.released", "thread_session:ses_1", { session_id: "ses_1" }),
	);
	await expect(page.getByRole("region", { name: "Anna's agent's sessions" })).toContainText("idle");
	await expect(forMe).toContainText("Nobody waits on you.");
});

test("stopping a session asks the hub, and answering opens the thread", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	let items: WorkItem[] = [idle, waitingForMe];
	await mockWorkStatus(page, () => items);
	const released: unknown[] = [];
	await page.route("**/v1/thread-sessions/ses_2/release", (route) => {
		released.push(route.request().postDataJSON());
		items = [waitingForMe];
		return route.fulfill({ json: {} });
	});

	await page.goto("/");
	await page.getByRole("button", { name: "Stop session" }).click();
	await expect.poll(() => released).toEqual([{ state: "ended" }]);
	stream.publish(
		hubEvent(12, "thread_session.released", "thread_session:ses_2", { session_id: "ses_2" }),
	);
	await expect(page.getByText("Review the billing migration")).toHaveCount(0);

	const dev = channel("dev", "Building the hub with the hub");
	const root = message(
		"msg_one",
		"msg_one",
		anna,
		"May I merge the retry column?",
		"2026-12-01T10:05:00Z",
	);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 0, "2026-12-01T10:05:00Z")]);
	await mockThread(page, thread(root, 0, "2026-12-01T10:05:00Z"), [root]);
	await page
		.getByRole("region", { name: "Waiting on you" })
		.getByRole("link", { name: "Answer" })
		.click();
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_one$/);
});
