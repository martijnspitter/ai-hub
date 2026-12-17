// "Copy terminal command" on a session line (#413, the web part of #400): copies `hub session tail <ses_…> --follow` for a
// session of your own agent and says where to run it. The transcript never reaches the hub or the web.

import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockRunners,
	mockServerInfo,
	mockSession,
	mockThread,
	mockThreadOverview,
	mockThreadSessions,
	mockUsers,
	mockWakeGrants,
	mockWorkStatus,
	overviewOf,
	thread,
	user,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type Actor = components["schemas"]["Actor"];
type Runner = components["schemas"]["Runner"];
type ThreadSession = components["schemas"]["ThreadSession"];
type WorkItem = components["schemas"]["WorkItem"];

const command = "hub session tail ses_1 --follow";
const bobsAgent: Actor = {
	type: "agent",
	id: "agt_bob",
	handle: "bob/agent",
	display_name: "Bob's agent",
	on_behalf_of: bob,
};

const laptop: Runner = {
	id: "run_laptop",
	agent_id: annasAgent.id,
	name: "hub daemon on anna-mbp",
	presence: "idle",
	presence_changed_at: "2026-12-01T10:30:00Z",
	harnesses: ["pi"],
	repos: [],
	isolation: { name: "none", version: "" },
	keep_awake: false,
	keeping_awake: false,
	setup: { version: "", checks: [] },
	health: { ok: true, checks: [] },
	can_serve: [],
	can_open_views: [],
	managed_clones_bytes: 0,
	registered_at: "2026-12-01T10:00:00Z",
	last_seen_at: "2026-12-01T10:31:00Z",
};
const session: ThreadSession = {
	id: "ses_1",
	agent: annasAgent,
	thread_id: "msg_root",
	harness: "pi",
	resume_id: "3f0c2a8e",
	mode: "talk",
	state: "working",
	holder: "hub-daemon@anna-mbp/1",
	held_until: "2099-12-01T10:35:00Z",
	repo: null,
	runner_id: laptop.id,
	stop_requested: false,
	created_at: "2026-12-01T10:31:00Z",
	updated_at: "2026-12-01T10:33:40Z",
};
const work: WorkItem = {
	id: "ses_1",
	kind: "session",
	section: "agent",
	state: "working",
	title: "Fix the flaky sync test",
	thread_id: "msg_root",
	channel_id: "spc_dev",
	channel_name: "dev",
	repo: null,
	mode: "talk",
	harness: "pi",
	since: new Date(Date.now() - 12 * 60_000).toISOString(),
	who: [],
	ask_id: null,
	session_id: "ses_1",
	stoppable: true,
	stop_requested: false,
	status: null,
};

const toast = (page: Page) => page.getByRole("list", { name: "Notices" });
const copy = (page: Page) => page.getByRole("button", { name: "Copy terminal command" });
const clipboard = (page: Page) => page.evaluate(() => navigator.clipboard.readText());

test.beforeEach(async ({ page, context }) => {
	await context.grantPermissions(["clipboard-read", "clipboard-write"]);
	await mockLiveEventStream(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockUsers(page, [user(anna), user(bob)]);
	await mockChannels(page, []);
	await mockRunners(page, [laptop]);
	await mockThreadSessions(page, [session]);
	await mockWakeGrants(page);
});

test("Work in progress copies the tail command of your agent's session and says where to run it", async ({
	page,
}) => {
	await mockWorkStatus(page, () => [work]);
	await page.goto("/");

	await copy(page).click();

	expect(await clipboard(page)).toBe(command);
	await expect(toast(page).getByText("Copied. Run it on hub daemon on anna-mbp")).toBeVisible();
});

test("the keybinding copies it for the selected session", async ({ page }) => {
	await mockWorkStatus(page, () => [work]);
	await page.goto("/");
	await expect(page.getByText("Fix the flaky sync test")).toBeVisible();

	await page.keyboard.press("j");
	await page.keyboard.press("c");

	await expect.poll(() => clipboard(page)).toBe(command);
	await expect(toast(page).getByText("Copied. Run it on hub daemon on anna-mbp")).toBeVisible();
});

test("the command centre lists it for the selected session", async ({ page }) => {
	await mockWorkStatus(page, () => [work]);
	await page.goto("/");
	await expect(page.getByText("Fix the flaky sync test")).toBeVisible();
	await page.keyboard.press("j");

	await page.keyboard.press("ControlOrMeta+k");
	await page.getByRole("option", { name: /Copy terminal command/ }).click();

	await expect.poll(() => clipboard(page)).toBe(command);
});

test("the sessions in My agent copy it too", async ({ page }) => {
	await page.goto("/agent");

	await copy(page).click();

	expect(await clipboard(page)).toBe(command);
	await expect(toast(page).getByText("Copied. Run it on hub daemon on anna-mbp")).toBeVisible();
});

test("without a known runner the toast does not name one", async ({ page }) => {
	await mockRunners(page, []);
	await mockWorkStatus(page, () => [work]);
	await page.goto("/");

	await copy(page).click();

	await expect(toast(page).getByText("Copied. Run it", { exact: true })).toBeVisible();
});

test("the thread panel offers it on your own agent's line, and not on another person's agent", async ({
	page,
}) => {
	const dev = channel("dev");
	const root = message("msg_root", "msg_root", annasAgent, "Plan", "2026-12-01T10:05:00Z");
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 0, root.created_at)]);
	await mockThread(page, thread(root, 0, root.created_at), [root]);
	await mockThreadOverview(page, "msg_root", () =>
		overviewOf("msg_root", {
			agents: [
				{
					agent: annasAgent,
					state: "working",
					runner_offline: false,
					since: "2026-12-01T10:35:00Z",
				},
				{
					agent: bobsAgent,
					state: "working",
					runner_offline: false,
					since: "2026-12-01T10:35:00Z",
				},
			],
		}),
	);
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/channels/dev/threads/msg_root");
	// The agents' lines are in the popover of the `Agents` tag (#652).
	const panel = page.getByRole("complementary", { name: "Overview" });
	await panel.getByRole("button", { name: "Agents: 2" }).click();
	const popover = page.getByRole("dialog");
	await expect(popover.getByText("Bob's agent is working…")).toBeVisible();

	await expect(copy(page)).toHaveCount(1);
	await expect(
		popover.getByRole("listitem").filter({ hasText: "Bob's agent" }).getByRole("button"),
	).toHaveCount(0);
	await copy(page).click();
	expect(await clipboard(page)).toBe(command);
});

test("a session of another person's agent shows no action", async ({ page }) => {
	await mockThreadSessions(page, [{ ...session, agent: bobsAgent }]);
	await page.goto("/agent");
	await expect(page.getByText("hub-daemon@anna-mbp/1")).toBeVisible();

	await expect(copy(page)).toHaveCount(0);
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`Work in progress with the copy action and its toast (${theme})`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await mockWorkStatus(page, () => [work]);
		await page.goto("/");
		await copy(page).click();
		await expect(toast(page).getByText("Copied. Run it on hub daemon on anna-mbp")).toBeVisible();

		await page.screenshot({ path: screenshotPath(`413-copy-tail-${theme}.png`), fullPage: true });
	});
}
