// Stop a session, stop a sub-agent and revoke a grant from anywhere (#450): three views of the command centre, each a
// list of what can be stopped or revoked. `↵` on a session or sub-agent asks to confirm first; a grant is revoked at
// once. The shortcut on a selection (`shift+x`) is unchanged.

import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	channel,
	message,
	mockAgentPresence,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockRunners,
	mockServerInfo,
	mockSession,
	mockThread,
	mockThreadSessions,
	mockWakeGrants,
	mockWorkStatus,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";
import { animationsDone } from "./settle";

type WorkItem = components["schemas"]["WorkItem"];
type Swarm = components["schemas"]["Swarm"];
type WakeGrant = components["schemas"]["WakeGrant"];

const running: WorkItem = {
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
	...running,
	id: "ses_2",
	state: "idle",
	title: "Review the billing migration",
	thread_id: "msg_two",
	repo: null,
	harness: "pi",
	session_id: "ses_2",
	status: null,
};
const ended: WorkItem = {
	...running,
	id: "ses_3",
	section: "done",
	state: "done",
	title: "Draft the release notes",
	session_id: "ses_3",
	stoppable: false,
	status: null,
};

const swarm: Swarm = {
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

const grant: WakeGrant = {
	id: "wgr_bob",
	agent: annasAgent,
	thread_id: "msg_one",
	sender: bob,
	ask_id: "ask_1",
	created_at: new Date(Date.now() - 3_600_000).toISOString(),
	expires_at: new Date(Date.now() + 86_400_000).toISOString(),
};

const palette = (page: Page) => page.getByRole("dialog", { name: "Command centre" });
const box = (page: Page) =>
	palette(page).getByRole("combobox", { name: "Search actions, places and messages" });
const rows = (page: Page) => palette(page).getByRole("listbox").getByRole("option");
const crumb = (page: Page, text: string) => palette(page).getByText(text, { exact: true });

/** Opens the command centre from the root and picks a row by what it says. */
async function pick(page: Page, name: string, crumbText: string) {
	await expect(page.getByRole("button", { name: /^Search…/ }).first()).toBeVisible();
	await page.keyboard.press("ControlOrMeta+k");
	await expect(box(page)).toBeFocused();
	await page.keyboard.type(name);
	await palette(page).getByRole("option", { name }).first().click();
	await expect(crumb(page, crumbText)).toBeVisible();
	await expect(box(page)).toBeFocused();
}

const dev = channel("dev", "Building the hub with the hub");
const root = message("msg_one", "msg_one", anna, "Flaky sync test", "2026-12-01T10:05:00Z");

test.beforeEach(async ({ page }) => {
	await page.setViewportSize({ width: 1440, height: 900 });
	await mockSession(page);
	await mockServerInfo(page);
	await mockLiveEventStream(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 0, "2026-12-01T10:05:00Z")]);
	await mockAgentPresence(page, () => "idle");
	await mockRunners(page, []);
	await mockThreadSessions(page, []);
	await mockWakeGrants(page, () => [grant]);
	// Opening the thread from the command centre reads it.
	await mockThread(page, thread(root, 0, "2026-12-01T10:05:00Z"), [root]);
});

test.describe("stop a session", () => {
	const stops = async (page: Page, items: { current: WorkItem[] }) => {
		const stopped: string[] = [];
		await page.route("**/v1/thread-sessions/*/stop", (route) => {
			stopped.push(new URL(route.request().url()).pathname.split("/")[3] ?? "");
			return route.fulfill({ status: 204 });
		});
		await mockWorkStatus(page, () => items.current);
		return stopped;
	};

	test("the root row is always there, from anywhere; the list has the sessions that can be stopped", async ({
		page,
	}) => {
		await stops(page, { current: [running, idle, ended] });
		await page.goto("/channels/dev");
		await pick(page, "Stop a session", "Stop a session");
		await expect(rows(page)).toHaveText([
			/Fix the flaky sync test\s*claude-code · working · for 12 min/,
			/Review the billing migration\s*pi · idle/,
		]);
		const detail = palette(page).getByRole("region", { name: "The session" });
		await expect(detail).toContainText("Fix the flaky sync test: working");
		await expect(detail).toContainText("#dev");
	});

	test("↵ asks first, then stops; Cancel leaves everything running", async ({ page }) => {
		const stopped = await stops(page, { current: [running, idle] });
		await page.goto("/");
		await pick(page, "Stop a session", "Stop a session");
		await page.keyboard.press("Enter");
		await expect(palette(page)).toBeHidden();
		const ask = page.getByRole("dialog", { name: "Stop this session?" });
		await expect(ask).toContainText("Fix the flaky sync test");
		await ask.getByRole("button", { name: "Cancel" }).click();
		await expect(ask).toHaveCount(0);
		expect(stopped).toEqual([]);

		await pick(page, "Stop a session", "Stop a session");
		await page.keyboard.press("Enter");
		await page
			.getByRole("dialog", { name: "Stop this session?" })
			.getByRole("button", { name: "Stop", exact: true })
			.click();
		await expect.poll(() => stopped).toEqual(["ses_1"]);
		await expect(page.getByRole("dialog", { name: "Stop this session?" })).toHaveCount(0);
	});

	test("⌘K offers the thread", async ({ page }) => {
		await stops(page, { current: [running] });
		await page.goto("/");
		await pick(page, "Stop a session", "Stop a session");
		await page.keyboard.press("ControlOrMeta+k");
		const actions = page.getByRole("menu", { name: "Actions for this result" });
		await expect(actions.getByRole("menuitem")).toHaveText([
			/Stop this session/,
			/Open the thread/,
		]);
		await actions.getByRole("menuitem", { name: "Open the thread" }).click();
		await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_one$/);
	});

	test("shift+x on a selected session still stops it at once", async ({ page }) => {
		const stopped = await stops(page, { current: [running] });
		await page.goto("/");
		await expect(page.getByText("Fix the flaky sync test").first()).toBeVisible();
		await page.keyboard.press("j");
		await page.keyboard.press("Shift+X");
		await expect.poll(() => stopped).toEqual(["ses_1"]);
	});

	test("nothing running says so", async ({ page }) => {
		await stops(page, { current: [ended] });
		await page.goto("/");
		await pick(page, "Stop a session", "Stop a session");
		await expect(palette(page)).toContainText("No session of your agent is running.");
	});

	test("a phone has the list without the detail pane", async ({ page }) => {
		await page.setViewportSize({ width: 390, height: 844 });
		await stops(page, { current: [running, idle] });
		await page.goto("/");
		await pick(page, "Stop a session", "Stop a session");
		await expect(rows(page)).toHaveCount(2);
		await expect(palette(page).getByRole("region", { name: "The session" })).toHaveCount(0);
		await page.screenshot({ path: screenshotPath("450-sessions-narrow.png") });
	});

	for (const theme of ["light", "dark", "high-contrast"] as const) {
		test(`the view and its confirmation read in ${theme}`, async ({ page }) => {
			await stops(page, { current: [running, idle] });
			await page.goto("/");
			await pick(page, "Stop a session", "Stop a session");
			await page.evaluate((value) => {
				document.documentElement.dataset.theme = value;
			}, theme);
			await expect(palette(page).getByRole("region", { name: "The session" })).toBeVisible();
			await page.screenshot({ path: screenshotPath(`450-sessions-${theme}.png`) });
			await page.keyboard.press("Enter");
			await expect(page.getByRole("dialog", { name: "Stop this session?" })).toBeVisible();
			await animationsDone(page); // the dialog fades in
			await page.screenshot({ path: screenshotPath(`450-stop-confirm-${theme}.png`) });
		});
	}
});

test.describe("stop a sub-agent", () => {
	const setup = async (page: Page, swarms: () => Swarm[] = () => [swarm]) => {
		await mockWorkStatus(page, () => [running], { swarms });
		await page.route("**/v1/swarms/swm_1", (route) => route.fulfill({ json: swarm }));
		for (const sub of swarm.sub_agents) {
			const root = {
				...message(sub.thread_id, sub.thread_id, annasAgent, sub.brief, sub.created_at),
				channel_id: "spc_swarm",
			};
			await mockThread(page, { ...thread(root, 0, sub.updated_at), kind: "swarm" }, [root]);
		}
		const stopped: unknown[] = [];
		await page.route("**/v1/swarms/swm_1/stop", (route) => {
			stopped.push(route.request().postDataJSON());
			return route.fulfill({ json: swarm });
		});
		return stopped;
	};

	test("lists the sub-agents at work with swarm, state and age, and the brief", async ({
		page,
	}) => {
		await setup(page);
		await page.goto("/channels/dev");
		await pick(page, "Stop a sub-agent", "Stop a sub-agent");
		await expect(rows(page)).toHaveText([
			/Anna's agent › sub-agent 1\s*Migrate the billing tests · running · for 20 min/,
		]);
		const detail = palette(page).getByRole("region", { name: "The sub-agent" });
		await expect(detail).toContainText("Migrate the billing tests");
		await expect(detail).toContainText("Port the invoice tests");
	});

	test("↵ asks first, then stops; Cancel leaves it running", async ({ page }) => {
		const stopped = await setup(page);
		await page.goto("/");
		await pick(page, "Stop a sub-agent", "Stop a sub-agent");
		await page.keyboard.press("Enter");
		const ask = page.getByRole("dialog", { name: "Stop this sub-agent?" });
		await expect(ask).toContainText("Anna's agent › sub-agent 1");
		await ask.getByRole("button", { name: "Cancel" }).click();
		expect(stopped).toEqual([]);

		await pick(page, "Stop a sub-agent", "Stop a sub-agent");
		await page.keyboard.press("Enter");
		await page
			.getByRole("dialog", { name: "Stop this sub-agent?" })
			.getByRole("button", { name: "Stop", exact: true })
			.click();
		await expect.poll(() => stopped).toEqual([{ sub_agent: 1 }]);
	});

	test("⌘K offers the swarm", async ({ page }) => {
		await setup(page);
		await page.goto("/");
		await pick(page, "Stop a sub-agent", "Stop a sub-agent");
		await page.keyboard.press("ControlOrMeta+k");
		await page
			.getByRole("menu", { name: "Actions for this result" })
			.getByRole("menuitem", { name: "Open the swarm" })
			.click();
		await expect(page).toHaveURL(/\/swarms\/swm_1$/);
	});

	test("shift+x on the selected sub-agent still stops it at once", async ({ page }) => {
		const stopped = await setup(page);
		await page.goto("/");
		await expect(page.getByRole("button", { name: "Stop sub-agent" })).toBeVisible();
		await page.keyboard.press("j");
		await page.keyboard.press("Shift+X");
		await expect.poll(() => stopped).toEqual([{ sub_agent: 1 }]);
	});

	test("nothing running says so", async ({ page }) => {
		await setup(page, () => []);
		await page.goto("/");
		await pick(page, "Stop a sub-agent", "Stop a sub-agent");
		await expect(palette(page)).toContainText("No sub-agent is running.");
	});

	test("a phone has the list without the detail pane", async ({ page }) => {
		await page.setViewportSize({ width: 390, height: 844 });
		await setup(page);
		await page.goto("/");
		await pick(page, "Stop a sub-agent", "Stop a sub-agent");
		await expect(rows(page)).toHaveCount(1);
		await expect(palette(page).getByRole("region", { name: "The sub-agent" })).toHaveCount(0);
		await page.screenshot({ path: screenshotPath("450-sub-agents-narrow.png") });
	});

	for (const theme of ["light", "dark", "high-contrast"] as const) {
		test(`the view reads in ${theme}`, async ({ page }) => {
			await setup(page);
			await page.goto("/");
			await pick(page, "Stop a sub-agent", "Stop a sub-agent");
			await page.evaluate((value) => {
				document.documentElement.dataset.theme = value;
			}, theme);
			await expect(palette(page).getByRole("region", { name: "The sub-agent" })).toBeVisible();
			await page.screenshot({ path: screenshotPath(`450-sub-agents-${theme}.png`) });
		});
	}
});

test.describe("revoke a grant", () => {
	test("lists the active grants and says what one allows; ↵ revokes at once", async ({ page }) => {
		await mockWorkStatus(page, () => []);
		const revoked = await mockWakeGrants(page, () => [grant]);
		await page.goto("/channels/dev");
		await pick(page, "Revoke a grant", "Revoke a grant");
		await expect(rows(page)).toHaveText([/Flaky sync test\s*Bob \(@bob\) · granted/]);
		await expect(palette(page).getByRole("region", { name: "The grant" })).toContainText(
			"wake your agent without asking you",
		);
		await page.keyboard.press("Enter");
		await expect(palette(page)).toBeHidden();
		await expect.poll(() => revoked).toEqual(["wgr_bob"]);
	});

	test("⌘K offers the thread", async ({ page }) => {
		await mockWorkStatus(page, () => []);
		await page.goto("/channels/dev");
		await pick(page, "Revoke a grant", "Revoke a grant");
		await page.keyboard.press("ControlOrMeta+k");
		await page
			.getByRole("menu", { name: "Actions for this result" })
			.getByRole("menuitem", { name: "Open the thread" })
			.click();
		await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_one$/);
	});

	test("shift+x on a selected grant on the agent page still revokes it", async ({ page }) => {
		const revoked = await mockWakeGrants(page, () => [grant]);
		await page.goto("/sessions");
		await expect(page.getByRole("list", { name: "Thread grants" })).toContainText("Bob (@bob)");
		await page.keyboard.press("j");
		await page.keyboard.press("Shift+X");
		await expect.poll(() => revoked).toEqual(["wgr_bob"]);
	});

	test("no grant says so", async ({ page }) => {
		await mockWorkStatus(page, () => []);
		await mockWakeGrants(page, () => []);
		await page.goto("/");
		await pick(page, "Revoke a grant", "Revoke a grant");
		await expect(palette(page)).toContainText("No active thread grants.");
	});

	test("a phone has the list without the detail pane", async ({ page }) => {
		await page.setViewportSize({ width: 390, height: 844 });
		await mockWorkStatus(page, () => []);
		await page.goto("/");
		await pick(page, "Revoke a grant", "Revoke a grant");
		await expect(rows(page)).toHaveCount(1);
		await expect(palette(page).getByRole("region", { name: "The grant" })).toHaveCount(0);
		await page.screenshot({ path: screenshotPath("450-grants-narrow.png") });
	});

	for (const theme of ["light", "dark", "high-contrast"] as const) {
		test(`the view reads in ${theme}`, async ({ page }) => {
			await mockWorkStatus(page, () => []);
			await page.goto("/");
			await pick(page, "Revoke a grant", "Revoke a grant");
			await page.evaluate((value) => {
				document.documentElement.dataset.theme = value;
			}, theme);
			await expect(palette(page).getByRole("region", { name: "The grant" })).toBeVisible();
			await page.screenshot({ path: screenshotPath(`450-grants-${theme}.png`) });
		});
	}
});
