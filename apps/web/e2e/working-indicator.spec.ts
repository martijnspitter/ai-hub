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
const t0 = "2026-12-01T10:05:01Z";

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
			activityChanged(i + 1, "msg_one", agent, "queued", `2026-12-01T10:05:0${i + 1}Z`),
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
