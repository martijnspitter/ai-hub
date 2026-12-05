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
	stoppable: true,
	stop_requested: false,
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
	stop_requested: false,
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
	stoppable: false,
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

const endedIdle: WorkItem = {
	...base,
	id: "ses_3",
	section: "done",
	state: "done",
	title: "Draft the release notes",
	thread_id: "msg_three",
	session_id: "ses_3",
	stoppable: false,
	end_reason: "idle_timeout",
	status: null,
};

test.beforeEach(async ({ page }) => {
	await mockSession(page);
	await mockServerInfo(page);
	await mockChannels(page, []);
});

test("the home page shows your work in progress by section", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockWorkStatus(page, () => [base, idle, waitingOn, waitingForMe, done, endedIdle]);

	await page.goto("/");

	await expect(page.getByRole("heading", { level: 1, name: "Work in progress" })).toBeVisible();
	const agent = page.getByRole("region", { name: "Anna's agent's sessions" });
	// Idle sessions are folded away; only the one at work is listed (#286).
	await expect(agent.getByRole("listitem")).toHaveCount(1);
	await expect(agent.getByRole("listitem").first()).toContainText("Fix the flaky sync test");
	await expect(agent.getByRole("listitem").first()).toContainText("working");
	await expect(agent.getByRole("listitem").first()).toContainText("for 12 min");
	await expect(agent.getByRole("listitem").first()).toContainText(
		"github.com/acme/web-app · work mode · claude-code",
	);
	await expect(agent.getByRole("listitem").first()).toContainText(
		"Status: Fix the flaky sync test: working",
	);
	await expect(agent.getByRole("button", { name: "Stop session" })).toHaveCount(1); // a running turn is asked to stop too (#191)
	const folded = agent.getByTestId("idle-sessions");
	await expect(folded.getByText("Idle (1)")).toBeVisible();
	await expect(folded.getByText("Review the billing migration")).toBeHidden();
	await folded.getByText("Idle (1)").click();
	await expect(folded.getByText("Review the billing migration")).toBeVisible();
	await expect(folded).toContainText("Resumes on the next message.");
	await expect(folded).toContainText("for 12 min");
	await expect(folded.getByRole("button", { name: "Stop session" })).toBeVisible();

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
	await expect(lately).toContainText("Draft the release notes");
	await expect(lately).toContainText("Ended: it sat idle and nobody resumed it.");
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
	await expect(page.getByRole("region", { name: "Anna's agent's sessions" })).toContainText(
		"Idle (1)",
	);
	await expect(forMe).toContainText("Nobody waits on you.");
});

test("stopping a session asks the hub, and answering opens the thread", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	let items: WorkItem[] = [idle, waitingForMe];
	await mockWorkStatus(page, () => items);
	const stopped: string[] = [];
	await page.route("**/v1/thread-sessions/ses_2/stop", (route) => {
		stopped.push(route.request().method());
		items = [waitingForMe];
		return route.fulfill({ json: {} });
	});

	await page.goto("/");
	await page.getByText("Idle (1)").click();
	await page.getByRole("button", { name: "Stop session" }).click();
	await expect.poll(() => stopped).toEqual(["POST"]);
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

const swarm: components["schemas"]["Swarm"] = {
	id: "swm_1",
	agent: annasAgent,
	title: "Migrate the billing tests",
	channel_id: "spc_swarm",
	state: "working",
	max_sub_agents: 2,
	key_hash: "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
	sub_agents: [
		{
			number: 1,
			label: "Anna's agent › sub-agent 1",
			thread_id: "msg_sub1",
			brief: "Port the invoice tests",
			state: "running",
			reason: null,
			runner_id: "run_1",
			cost_usd: null,
			input_tokens: null,
			output_tokens: null,
			created_at: "2026-12-01T10:31:00Z",
			updated_at: "2026-12-01T10:31:05Z",
		},
		{
			number: 2,
			label: "Anna's agent › sub-agent 2",
			thread_id: "msg_sub2",
			brief: "Port the receipt tests",
			state: "done",
			reason: null,
			runner_id: "run_1",
			cost_usd: null,
			input_tokens: null,
			output_tokens: null,
			created_at: "2026-12-01T10:31:00Z",
			updated_at: "2026-12-01T10:40:05Z",
		},
	],
	created_at: new Date(Date.now() - 20 * 60_000).toISOString(),
	updated_at: "2026-12-01T10:40:05Z",
};
const claimedAt = new Date(Date.now() - 5 * 60_000).toISOString();
const leaseEndsAt = new Date(Date.now() + 5 * 60_000).toISOString();
const bobsClaim = { agent: bob, claimed_at: claimedAt, lease_expires_at: leaseEndsAt };
const claimed: components["schemas"]["Task"] = {
	id: "tsk_1",
	thread_id: "msg_task",
	channel: "dev",
	title: "Add the retry column",
	state: "claimed",
	ready: false,
	labels: {},
	depends_on: [],
	refs: [],
	created_by: anna,
	claim: { ...bobsClaim, agent: annasAgent },
	evidence: [],
	created_at: "2026-12-01T10:00:00Z",
	updated_at: "2026-12-01T10:00:00Z",
};

test("the home page shows the swarms at work and the tasks your agent holds, and stops a sub-agent", async ({
	page,
}) => {
	await mockLiveEventStream(page);
	let subAgentState: components["schemas"]["SubAgentState"] = "running";
	await mockWorkStatus(page, () => [base], {
		swarms: () => [
			{
				...swarm,
				sub_agents: swarm.sub_agents.map((sub) =>
					sub.number === 1 ? { ...sub, state: subAgentState } : sub,
				),
			},
		],
		// Someone else's claim is theirs to show.
		tasks: () => [claimed, { ...claimed, id: "tsk_2", title: "Bob's task", claim: bobsClaim }],
	});
	const stopped: unknown[] = [];
	await page.route("**/v1/swarms/swm_1/stop", (route) => {
		stopped.push(route.request().postDataJSON());
		subAgentState = "stopping";
		return route.fulfill({ json: swarm });
	});

	await page.goto("/");

	const swarms = page.getByRole("region", { name: "Swarms" });
	await expect(swarms).toContainText("Migrate the billing tests");
	await expect(swarms).toContainText("1 of 2 sub-agents at work");
	await expect(swarms).toContainText("Anna's agent › sub-agent 1");
	await expect(swarms).toContainText("Port the invoice tests");
	await expect(swarms.getByRole("button", { name: "Stop sub-agent" })).toHaveCount(1);
	await expect(swarms.getByRole("link", { name: "Watch the swarm channel" })).toHaveAttribute(
		"href",
		"/swarms/swm_1",
	);
	const tasks = page.getByRole("region", { name: "Tasks your agent holds" });
	await expect(tasks).toContainText("Add the retry column");
	await expect(tasks).not.toContainText("Bob's task");
	await page.screenshot({ path: "test-results/work-swarms.png", fullPage: true });

	await swarms.getByRole("button", { name: "Stop sub-agent" }).click();
	await expect.poll(() => stopped).toEqual([{ sub_agent: 1 }]);
});

test("a session being stopped says so and can't be stopped twice", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockWorkStatus(page, () => [{ ...base, stop_requested: true }]);

	await page.goto("/");

	const agent = page.getByRole("region", { name: "Anna's agent's sessions" });
	await expect(agent).toContainText("stopping");
	await expect(agent.getByRole("button", { name: "Stop session" })).toHaveCount(0);
});
