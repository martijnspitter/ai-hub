// What an agent is doing in a thread (#279): from "will pick this up" to a rotating "pondering…" until the reply
// arrives, kept current by the hub's `thread.agent_activity_changed` events. Nothing polls.
import { expect, test } from "@playwright/test";
import {
	activityChanged,
	anna,
	annasAgent,
	bob,
	channel,
	message,
	messagePosted,
	mockAgentPresence,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockTasks,
	mockThread,
	mockThreadActivity,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const dev = channel("dev", "Building the hub with the hub");
const root = message(
	"msg_one",
	"msg_one",
	bob,
	"@anna/agent can you look at the flaky test?",
	"2026-12-01T10:05:00Z",
);
const bobsAgent = {
	...annasAgent,
	id: "agt_bob",
	handle: "bob/agent",
	display_name: "Bob's agent",
	on_behalf_of: bob,
};
const carolsAgent = {
	...annasAgent,
	id: "agt_carol",
	handle: "carol/agent",
	display_name: "Carol's agent",
};
const davesAgent = {
	...annasAgent,
	id: "agt_dave",
	handle: "dave/agent",
	display_name: "Dave's agent",
};
const erinsAgent = {
	...annasAgent,
	id: "agt_erin",
	handle: "erin/agent",
	display_name: "Erin's agent",
};
// Recent, so a queued wake isn't yet "no runner has picked this up" (#332).
const t0 = new Date().toISOString();

async function open(page: import("@playwright/test").Page) {
	const stream = await mockLiveEventStream(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockAgentPresence(page, () => "idle");
	await mockTasks(page, () => []);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 0, "2026-12-01T10:05:00Z")]);
	await mockThread(page, thread(root, 0, "2026-12-01T10:05:00Z"), [root]);
	await mockThreadActivity(page, "msg_one");
	await page.goto("/channels/dev/threads/msg_one");
	await expect(page.getByRole("heading", { name: /can you look at the flaky test/ })).toBeVisible();
	return stream;
}

test("shows that an agent will answer, then what it does, until the reply replaces it", async ({
	page,
}) => {
	const stream = await open(page);
	const indicator = page.getByRole("list", { name: "Agents answering in this thread" });
	await expect(indicator).toHaveCount(0);

	stream.publish(
		activityChanged(1, "msg_one", annasAgent, "needs_approval", t0, { ask_id: "ask_1" }),
	);
	await expect(indicator).toContainText("Waiting for Anna to let their agent respond…");

	stream.publish(activityChanged(2, "msg_one", annasAgent, "queued", t0, { runner_offline: true }));
	await expect(indicator).toContainText("Anna's agent will pick this up…");
	await expect(indicator).toContainText("Its runner is offline.");

	stream.publish(activityChanged(3, "msg_one", annasAgent, "starting", t0));
	await expect(indicator).toContainText("Anna's agent is starting…");

	stream.publish(activityChanged(4, "msg_one", annasAgent, "working", new Date().toISOString()));
	await expect(indicator).toContainText("Anna's agent is");
	const verb = indicator.getByTestId("working-verb");
	await expect(verb).toBeVisible();
	await expect(indicator).toContainText("· 0s");
	await page.screenshot({ path: screenshotPath("working-indicator-working.png"), fullPage: true });
	// The verb rotates, every few seconds.
	const first = await verb.textContent();
	await expect.poll(() => verb.textContent(), { timeout: 7000 }).not.toBe(first);

	stream.publish(activityChanged(5, "msg_one", annasAgent, "waiting", new Date().toISOString()));
	await expect(indicator).toContainText("Anna's agent is waiting for an answer…");

	// The reply takes its place.
	const reply = message(
		"msg_two",
		"msg_one",
		annasAgent,
		"The test depends on the clock.",
		"2026-12-01T10:06:00Z",
	);
	stream.publish(
		messagePosted(6, reply),
		activityChanged(7, "msg_one", annasAgent, "idle", "2026-12-01T10:06:00Z"),
	);
	await expect(page.getByText("The test depends on the clock.")).toBeVisible();
	await expect(indicator).toHaveCount(0);
});

test("with reduced motion the verb doesn't rotate", async ({ page }) => {
	await page.emulateMedia({ reducedMotion: "reduce" });
	const stream = await open(page);
	stream.publish(activityChanged(1, "msg_one", annasAgent, "working", new Date().toISOString()));
	const indicator = page.getByRole("list", { name: "Agents answering in this thread" });
	await expect(indicator).toContainText("Anna's agent is working…");
	await expect(indicator.getByTestId("working-verb")).toHaveCount(0);
});

test("several agents each get a line, at most three, then a count", async ({ page }) => {
	const stream = await open(page);
	const agents = [annasAgent, bobsAgent, carolsAgent, davesAgent, erinsAgent];
	stream.publish(
		...agents.map((agent, i) =>
			activityChanged(
				i + 1,
				"msg_one",
				agent,
				"queued",
				new Date(Date.now() + i * 1000).toISOString(),
			),
		),
	);
	const indicator = page.getByRole("list", { name: "Agents answering in this thread" });
	await expect(indicator.getByRole("listitem")).toHaveCount(4);
	await expect(indicator).toContainText("Anna's agent will pick this up…");
	await expect(indicator).toContainText("Carol's agent will pick this up…");
	await expect(indicator).not.toContainText("Dave's agent");
	await expect(indicator).toContainText("+2 more");
});

test("a failed turn says so quietly, and Try again asks the agent in the thread", async ({
	page,
}) => {
	const stream = await open(page);
	const posted: string[] = [];
	await page.route(
		(url) => url.pathname === "/v1/threads/msg_one/replies",
		(route) => {
			posted.push((route.request().postDataJSON() as { body: string }).body);
			return route.fulfill({
				status: 201,
				json: message("msg_three", "msg_one", anna, posted.at(-1) ?? "", "2026-12-01T10:07:00Z"),
			});
		},
	);
	stream.publish(activityChanged(1, "msg_one", annasAgent, "failed", t0));
	const indicator = page.getByRole("list", { name: "Agents answering in this thread" });
	await expect(indicator).toContainText("Anna's agent couldn't finish.");
	await page.screenshot({ path: screenshotPath("working-indicator-failed.png"), fullPage: true });
	await indicator.getByRole("button", { name: "Try again" }).click();
	await expect.poll(() => posted).toEqual(["@anna/agent please try again."]);
});

test("a thread read while an agent works shows it at once", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockAgentPresence(page, () => "idle");
	await mockTasks(page, () => []);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 0, "2026-12-01T10:05:00Z")]);
	await mockThread(page, thread(root, 0, "2026-12-01T10:05:00Z"), [root]);
	await mockThreadActivity(page, "msg_one", () => [
		{ agent: annasAgent, state: "starting", runner_offline: false, since: t0 },
	]);
	await page.goto("/channels/dev/threads/msg_one");
	await expect(page.getByRole("list", { name: "Agents answering in this thread" })).toContainText(
		"Anna's agent is starting…",
	);
});

const myRoot = message(
	"msg_one",
	"msg_one",
	anna,
	"@bob/agent can you review the plan?",
	"2026-12-01T10:05:00Z",
);
const themes = ["light", "dark", "high-contrast"] as const;

async function openMine(page: import("@playwright/test").Page) {
	const stream = await mockLiveEventStream(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockAgentPresence(page, () => "idle");
	await mockTasks(page, () => []);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(myRoot, 0, "2026-12-01T10:05:00Z")]);
	await mockThread(page, thread(myRoot, 0, "2026-12-01T10:05:00Z"), [myRoot]);
	await mockThreadActivity(page, "msg_one");
	await page.goto("/channels/dev/threads/msg_one");
	await expect(page.getByRole("heading", { name: /can you review the plan/ })).toBeVisible();
	return stream;
}

for (const theme of themes) {
	test(`a message sent during a long turn says it is next, and the reply clears it (${theme})`, async ({
		page,
	}) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		const stream = await openMine(page);
		const indicator = page.getByRole("list", { name: "Agents answering in this thread" });
		const since = new Date().toISOString();

		stream.publish(activityChanged(1, "msg_one", bobsAgent, "working", since));
		await expect(indicator).toContainText("Bob's agent is");
		await expect(indicator.getByTestId("activity-queued")).toHaveCount(0);

		// Mine, the only one waiting.
		const mine = message("msg_mine", "msg_one", anna, "and the tests?", "2026-12-01T10:06:00Z");
		stream.publish(
			messagePosted(2, mine),
			activityChanged(3, "msg_one", bobsAgent, "working", since, {
				queued_count: 1,
				queued_message_ids: ["msg_mine"],
			}),
		);
		await expect(indicator.getByTestId("activity-queued")).toHaveText("· your message is next");
		await page.screenshot({
			path: screenshotPath(`working-line-next-${theme}.png`),
			fullPage: true,
		});

		// Someone else's, and then several.
		const theirs = message("msg_theirs", "msg_one", bob, "also the docs", "2026-12-01T10:06:30Z");
		stream.publish(
			messagePosted(4, theirs),
			activityChanged(5, "msg_one", bobsAgent, "working", since, {
				queued_count: 2,
				queued_message_ids: ["msg_mine", "msg_theirs"],
			}),
		);
		await expect(indicator.getByTestId("activity-queued")).toHaveText("· 2 messages waiting");
		await page.screenshot({
			path: screenshotPath(`working-line-waiting-${theme}.png`),
			fullPage: true,
		});
		stream.publish(
			activityChanged(6, "msg_one", bobsAgent, "working", since, {
				queued_count: 1,
				queued_message_ids: ["msg_theirs"],
			}),
		);
		await expect(indicator.getByTestId("activity-queued")).toHaveText("· 1 message waiting");

		// The agent starts its next turn: an event without queued_* clears it.
		stream.publish(activityChanged(7, "msg_one", bobsAgent, "working", since));
		await expect(indicator.getByTestId("activity-queued")).toHaveCount(0);

		const reply = message(
			"msg_reply",
			"msg_one",
			bobsAgent,
			"Plan and tests look fine.",
			"2026-12-01T10:07:00Z",
		);
		stream.publish(
			messagePosted(8, reply),
			activityChanged(9, "msg_one", bobsAgent, "idle", "2026-12-01T10:07:00Z"),
		);
		await expect(page.getByText("Plan and tests look fine.")).toBeVisible();
		await expect(indicator).toHaveCount(0);
	});
}

for (const theme of themes) {
	test(`a wake nobody picks up says so after two minutes (${theme})`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await page.clock.install({ time: new Date("2026-12-01T10:05:00Z") });
		const stream = await openMine(page);
		const indicator = page.getByRole("list", { name: "Agents answering in this thread" });
		stream.publish(
			activityChanged(1, "msg_one", bobsAgent, "queued", "2026-12-01T10:05:00Z", {
				runner_offline: true,
			}),
		);
		await expect(indicator).toContainText("Bob's agent will pick this up…");

		await page.clock.runFor(119_000);
		await expect(indicator).toContainText("Bob's agent will pick this up…");

		await page.clock.runFor(6_000);
		await expect(indicator).toContainText("No runner has picked this up yet · 2 min");
		await page.clock.runFor(3 * 60_000);
		await expect(indicator).toContainText("No runner has picked this up yet · 5 min");
		await page.screenshot({
			path: screenshotPath(`working-line-unclaimed-${theme}.png`),
			fullPage: true,
		});

		// A runner takes it after all.
		stream.publish(activityChanged(2, "msg_one", bobsAgent, "starting", "2026-12-01T10:10:00Z"));
		await expect(indicator).toContainText("Bob's agent is starting…");
	});
}
