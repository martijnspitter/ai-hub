// Cost visibility (#322): what your agent's sessions used, as numbers. On Work in progress per session and per swarm
// (the Sessions place of #281 doesn't exist yet), and per day and week in Settings → My agent. A turn without a reported
// cost is never shown as $0.

import type { components } from "../src/shared/api/schema.gen";
import { expect, test } from "./fixtures";
import {
	annasAgent,
	hubEvent,
	mockChannels,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockUsage,
	mockWorkStatus,
	noUsage,
	usageReportedPayload,
	usageTotals,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type Usage = components["schemas"]["Usage"];
type WorkItem = components["schemas"]["WorkItem"];

const today = new Date().toISOString().slice(0, 10);
const yesterday = new Date(Date.now() - 86_400_000).toISOString().slice(0, 10);

const session: WorkItem = {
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
	status: null,
};
const second: WorkItem = {
	...session,
	id: "ses_2",
	title: "Review the billing migration",
	thread_id: "msg_two",
	session_id: "ses_2",
};

const usage: Usage = {
	...noUsage,
	total: usageTotals({ turns: 6, cost_usd: 0.84, turns_without_cost: 2 }),
	by_day: [
		{ day: today, ...usageTotals({ turns: 4, cost_usd: 0.84, turns_without_cost: 1 }) },
		{
			day: yesterday,
			...usageTotals({
				turns: 2,
				input_tokens: 812,
				output_tokens: 90,
				cost_usd: 0,
				turns_without_cost: 2,
			}),
		},
	],
	by_session: [
		{
			session_id: "ses_1",
			thread_id: "msg_one",
			harness: "claude-code",
			...usageTotals({ turns: 3, input_tokens: 81_000, output_tokens: 6_400, cost_usd: 0.42 }),
		},
		{
			session_id: "ses_9",
			thread_id: "msg_nine",
			harness: "pi",
			...usageTotals({ turns: 1, cost_usd: 0, turns_without_cost: 1 }),
		},
	],
	by_swarm: [
		{
			swarm_id: "swm_1",
			...usageTotals({ turns: 2, cost_usd: 0, turns_without_cost: 2 }),
		},
	],
};

test.beforeEach(async ({ page }) => {
	await mockSession(page);
	await mockServerInfo(page);
	await mockChannels(page, []);
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`Work in progress shows usage per session and swarm, and the week (${theme})`, async ({
		page,
	}) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await mockLiveEventStream(page);
		await mockUsage(page, () => usage);
		await mockWorkStatus(page, () => [session, second], {
			swarms: () => [
				{
					id: "swm_1",
					agent: annasAgent,
					title: "Migrate the billing tests",
					channel_id: "spc_swarm",
					state: "working",
					max_sub_agents: 2,
					key_hash: "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
					sub_agents: [],
					created_at: "2026-12-01T10:30:00Z",
					updated_at: "2026-12-01T10:30:00Z",
				},
			],
		});

		await page.goto("/");

		const week = page.getByTestId("usage-summary");
		await expect(week).toContainText("Usage, last 7 days");
		await expect(week).toContainText("162k in · 13k out");
		await expect(week).toContainText("$0.84 + 2 without cost");
		await expect(page.getByTestId("usage-session")).toHaveCount(2);
		await expect(page.getByTestId("usage-session").first()).toContainText("81k in · 6.4k out");
		await expect(page.getByTestId("usage-session").first()).toContainText("$0.42");
		// A session with no turn reported yet says so, it isn't a zero.
		await expect(page.getByTestId("usage-session").nth(1)).toHaveText("No usage reported yet");
		// A swarm whose turns reported no cost: no cost, never $0.
		const swarms = page.getByRole("region", { name: "Swarms" });
		await expect(swarms.getByTestId("usage-swarm")).toContainText("no cost reported");
		await expect(swarms.getByTestId("usage-swarm")).not.toContainText("$0");
		await page.screenshot({ path: screenshotPath(`322-work-usage-${theme}.png`), fullPage: true });
	});
}

test("Work in progress reads the usage again when a turn is reported", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	let current: Usage = noUsage;
	const reads = await mockUsage(page, () => current);
	await mockWorkStatus(page, () => [session]);

	await page.goto("/");
	await expect(page.getByTestId("usage-session")).toHaveText("No usage reported yet");
	const before = reads.count;

	current = usage;
	stream.publish(
		hubEvent(
			1,
			"thread_session.usage_reported",
			"thread_session:ses_1",
			usageReportedPayload("ses_1"),
		),
	);

	await expect(page.getByTestId("usage-session")).toContainText("$0.42");
	expect(reads.count).toBeGreaterThan(before);
});

test("Work in progress says when usage can't be read, and retries", async ({ page }) => {
	await mockLiveEventStream(page);
	let answer: Usage | "failed" = "failed";
	await mockUsage(page, () => answer);
	await mockWorkStatus(page, () => [session]);

	await page.goto("/");
	const summary = page.getByTestId("usage-summary");
	await expect(summary).toContainText("Couldn't load usage.");
	// The rest of the page works, and a quiet failure raises no notice.
	await expect(page.getByText("Fix the flaky sync test").first()).toBeVisible();

	answer = usage;
	await summary.getByRole("button", { name: "Try again" }).click();
	await expect(summary).toContainText("162k in · 13k out");
});

test("Settings → My agent shows the week and each day", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockUsage(page, () => usage);
	await page.route("**/v1/me/agent/swarm-settings", (route) =>
		route.fulfill({
			json: { model: "", sub_agent_model: "", max_sub_agents: 0, hub_max_sub_agents: 4 },
		}),
	);

	await page.goto("/settings/agent");

	const panel = page.getByTestId("agent-usage");
	await expect(panel.getByTestId("usage-week")).toContainText("$0.84 + 2 without cost");
	await expect(panel.getByTestId("usage-day")).toHaveCount(2);
	await expect(panel.getByTestId("usage-day").first()).toContainText("Today");
	await expect(panel.getByTestId("usage-day").first()).toContainText("$0.84 + 1 without cost");
	await expect(panel.getByTestId("usage-day").nth(1)).toContainText("Yesterday");
	await expect(panel.getByTestId("usage-day").nth(1)).toContainText("812 in · 90 out");
	await expect(panel.getByTestId("usage-day").nth(1)).toContainText("no cost reported");
	await page.screenshot({ path: screenshotPath("322-settings-usage.png"), fullPage: true });
});

test("Settings → My agent has an empty and an error state", async ({ page }) => {
	await mockLiveEventStream(page);
	let answer: Usage | "failed" = noUsage;
	await mockUsage(page, () => answer);
	await page.route("**/v1/me/agent/swarm-settings", (route) =>
		route.fulfill({
			json: { model: "", sub_agent_model: "", max_sub_agents: 0, hub_max_sub_agents: 4 },
		}),
	);

	await page.goto("/settings/agent");
	const panel = page.getByTestId("agent-usage");
	await expect(panel).toContainText("No usage reported in the last 7 days");

	answer = "failed";
	await page.reload();
	await expect(panel).toContainText("Couldn't load usage.");
});
