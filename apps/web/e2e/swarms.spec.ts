// Swarms in the web (#191): watch a swarm channel read-only, and set how your agent's swarms run.

import type { components } from "../src/shared/api/schema.gen";
import { expect, test } from "./fixtures";
import {
	annasAgent,
	hubEvent,
	message,
	messagePostedPayload,
	mockChannels,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	thread,
} from "./hub-mocks";

type Swarm = components["schemas"]["Swarm"];
type Settings = components["schemas"]["SwarmSettings"];

const sub = (number: number, state: components["schemas"]["SubAgentState"]) => ({
	number,
	label: `Anna's agent › sub-agent ${number}`,
	thread_id: `msg_sub${number}`,
	brief: `Brief ${number}`,
	state,
	reason: state === "failed" ? "the harness exited 1" : null,
	runner_id: "run_1",
	cost_usd: null,
	input_tokens: null,
	output_tokens: null,
	created_at: "2026-12-01T10:31:00Z",
	updated_at: "2026-12-01T10:31:05Z",
});
const swarm: Swarm = {
	id: "swm_1",
	agent: annasAgent,
	title: "Migrate the billing tests",
	channel_id: "spc_swarm",
	state: "working",
	max_sub_agents: 2,
	key_hash: "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
	sub_agents: [sub(1, "running"), sub(2, "failed")],
	created_at: "2026-12-01T10:30:00Z",
	updated_at: "2026-12-01T10:31:05Z",
};

const swarmMessage = (id: string, threadId: string, body: string, at: string) => ({
	...message(id, threadId, annasAgent, body, at),
	channel_id: "spc_swarm",
});

test.beforeEach(async ({ page }) => {
	await mockSession(page);
	await mockServerInfo(page);
	await mockChannels(page, []);
});

test("a swarm channel is read-only: its sub-agents, their state and what they wrote, live", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	let replies: components["schemas"]["Message"][] = [];
	const root1 = swarmMessage("msg_sub1", "msg_sub1", "Brief 1", "2026-12-01T10:31:00Z");
	const root2 = swarmMessage("msg_sub2", "msg_sub2", "Brief 2", "2026-12-01T10:31:00Z");
	await page.route("**/v1/swarms/swm_1", (route) => route.fulfill({ json: swarm }));
	await page.route(
		(url) => url.pathname === "/v1/threads/msg_sub1",
		(route) =>
			route.fulfill({
				json: {
					thread: { ...thread(root1, replies.length, "2026-12-01T10:32:00Z"), kind: "swarm" },
					messages: [root1, ...replies],
					next_cursor: null,
				},
			}),
	);
	await page.route(
		(url) => url.pathname === "/v1/threads/msg_sub2",
		(route) =>
			route.fulfill({
				json: {
					thread: { ...thread(root2, 0, "2026-12-01T10:31:00Z"), kind: "swarm" },
					messages: [root2],
					next_cursor: null,
				},
			}),
	);

	await page.goto("/swarms/swm_1");

	await expect(
		page.getByRole("heading", { level: 1, name: "Migrate the billing tests" }),
	).toBeVisible();
	await expect(page.getByText("Read-only: only your agent's swarm writes here")).toBeVisible();
	const first = page.getByRole("region", { name: "Anna's agent › sub-agent 1" });
	await expect(first).toContainText("running");
	await expect(first).toContainText("Brief 1");
	const second = page.getByRole("region", { name: "Anna's agent › sub-agent 2" });
	await expect(second).toContainText("failed");
	await expect(second).toContainText("the harness exited 1");
	// Read-only: nothing to type into, nothing to send.
	await expect(page.getByRole("textbox")).toHaveCount(0);
	await expect(page.getByRole("button", { name: /send|post/i })).toHaveCount(0);

	replies = [swarmMessage("msg_r1", "msg_sub1", "Ported **12** tests", "2026-12-01T10:35:00Z")];
	stream.publish(
		hubEvent(20, "message.posted", "thread:msg_sub1", messagePostedPayload("msg_r1", "msg_sub1")),
	);
	await expect(first).toContainText("Ported 12 tests");
	await page.screenshot({ path: "test-results/swarm-channel.png", fullPage: true });
});

test("a sub-agent's brief is folded to its first line and opens on request; replies are not folded", async ({
	page,
}) => {
	await mockLiveEventStream(page);
	const root = swarmMessage(
		"msg_sub1",
		"msg_sub1",
		"Port the invoices\n\nUse the new client.\nDone when green.",
		"2026-12-01T10:31:00Z",
	);
	const reply = swarmMessage("msg_r1", "msg_sub1", "Line one\nLine two", "2026-12-01T10:35:00Z");
	await page.route("**/v1/swarms/swm_1", (route) =>
		route.fulfill({ json: { ...swarm, sub_agents: [sub(1, "running")] } }),
	);
	await page.route(
		(url) => url.pathname === "/v1/threads/msg_sub1",
		(route) =>
			route.fulfill({
				json: {
					thread: { ...thread(root, 1, "2026-12-01T10:35:00Z"), kind: "swarm" },
					messages: [root, reply],
					next_cursor: null,
				},
			}),
	);
	await page.goto("/swarms/swm_1");
	const region = page.getByRole("region", { name: "Anna's agent › sub-agent 1" });
	await expect(region).toContainText("Port the invoices");
	await expect(region.getByText("Done when green.")).toBeHidden();
	await expect(region).toContainText("Line two");

	await region.locator("summary").focus();
	await page.keyboard.press("Enter");
	await expect(region.getByText("Done when green.")).toBeVisible();
	await expect(region.getByText("Hide brief")).toBeVisible();
});

test("the owner sets how the agent's swarms run", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	let settings: Settings = {
		model: "",
		sub_agent_model: "",
		max_sub_agents: 4,
		hub_max_sub_agents: 4,
	};
	const saved: unknown[] = [];
	await page.route("**/v1/me/agent/swarm-settings", (route) => {
		if (route.request().method() === "POST") {
			const body = route.request().postDataJSON() as Partial<Settings>;
			saved.push(body);
			settings = { ...settings, ...body };
			return route.fulfill({ json: settings });
		}
		return route.fulfill({ json: settings });
	});

	await page.goto("/sessions");
	await page.getByRole("link", { name: "Swarm settings" }).click();
	await expect(page).toHaveURL(/\/settings\/agent$/);
	await expect(page.getByRole("heading", { level: 1, name: "Agent" })).toBeVisible();

	const save = page.getByRole("button", { name: "Save", exact: true });
	await expect(save).toBeDisabled();
	await page.getByLabel("Model for your agent's own turns").fill("claude-opus-4-5");
	await page.getByLabel("Model for its sub-agents").fill("claude-sonnet-4-5");
	await expect(page.getByLabel("Sub-agents at work at once")).toHaveValue("4");
	await expect(
		page.getByText("Your machine runs this many at once. A running swarm follows it right away."),
	).toBeVisible();
	// Not a number of 1 or more: refused before it is sent.
	await page.getByLabel("Sub-agents at work at once").fill("0");
	await expect(page.getByText("Use a whole number of 1 or more.")).toBeVisible();
	await expect(save).toBeDisabled();
	// No upper bound: the owner knows their hardware.
	await page.getByLabel("Sub-agents at work at once").fill("12");
	await expect(save).toBeEnabled();
	await page.screenshot({ path: "test-results/swarm-settings.png", fullPage: true });
	await save.click();
	await expect
		.poll(() => saved)
		.toEqual([
			{ model: "claude-opus-4-5", sub_agent_model: "claude-sonnet-4-5", max_sub_agents: 12 },
		]);

	// The save comes back as an event: the settings are what was typed, so there is nothing left to save.
	stream.publish(
		hubEvent(30, "swarm.settings_updated", `agent:${annasAgent.id}`, {
			agent_id: annasAgent.id,
			model: "claude-opus-4-5",
			sub_agent_model: "claude-sonnet-4-5",
			max_sub_agents: 12,
		}),
	);
	await expect(save).toBeDisabled();
});
