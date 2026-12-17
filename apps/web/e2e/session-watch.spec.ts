// "Watch live" on a session line (#724, the web part of #706): asks the session's runner to open a live terminal view in
// the viewer it found (Rex). It replaces "Copy terminal command" only where the runner reports a viewer; the daemon's
// answer arrives on the event stream. Without a viewer the web looks exactly as before.

import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	eventOf,
	mockChannels,
	mockLiveEventStream,
	mockRunners,
	mockServerInfo,
	mockSession,
	mockThreadSessions,
	mockUsers,
	mockWakeGrants,
	mockWorkStatus,
	user,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type Runner = components["schemas"]["Runner"];
type ThreadSession = components["schemas"]["ThreadSession"];
type WorkItem = components["schemas"]["WorkItem"];

const command = "hub session tail ses_1 --follow";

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
	can_open_views: ["rex"],
	managed_clones_bytes: 0,
	registered_at: "2026-12-01T10:00:00Z",
	last_seen_at: "2026-12-01T10:31:00Z",
};
const withoutRex: Runner = { ...laptop, can_open_views: [] };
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

const answered = (result: string, notice: string) =>
	eventOf(
		{
			seq: 1,
			id: "evt_1",
			occurred_at: "2026-12-01T10:40:00Z",
			actor: annasAgent,
			subject: "thread_session:ses_1",
		},
		"runner.view_answered",
		{
			request_id: "vwr_1",
			session_id: "ses_1",
			runner_id: laptop.id,
			owner_id: anna.id,
			result,
			notice,
		},
	);

const toast = (page: Page) => page.getByRole("list", { name: "Notices" });
const watch = (page: Page) => page.getByRole("button", { name: "Watch live" });
const copy = (page: Page) => page.getByRole("button", { name: "Copy terminal command" });
const clipboard = (page: Page) => page.evaluate(() => navigator.clipboard.readText());

/** `POST /v1/thread-sessions/ses_1/view` (open_session_view): 202, or the problem. Returns the requests it got. */
async function mockOpenView(page: Page, problem?: { status: number; code: string }) {
	const requests: string[] = [];
	await page.route(
		(url) => url.pathname === "/v1/thread-sessions/ses_1/view",
		(route) => {
			requests.push(route.request().method());
			if (problem) {
				return route.fulfill({
					status: problem.status,
					contentType: "application/problem+json",
					json: {
						type: "about:blank",
						title: "No viewer on that runner",
						status: problem.status,
						code: problem.code,
						hint: "Copy the command instead.",
					},
				});
			}
			return route.fulfill({
				status: 202,
				json: {
					id: "vwr_1",
					session_id: "ses_1",
					viewer: "rex",
					state: "requested",
					requested_at: "2026-12-01T10:40:00Z",
				},
			});
		},
	);
	return requests;
}

test.beforeEach(async ({ page, context }) => {
	await context.grantPermissions(["clipboard-read", "clipboard-write"]);
	await mockServerInfo(page);
	await mockSession(page);
	await mockUsers(page, [user(anna), user(bob)]);
	await mockChannels(page, []);
	await mockRunners(page, [laptop]);
	await mockThreadSessions(page, [session]);
	await mockWakeGrants(page);
	await mockWorkStatus(page, () => [work]);
});

test("Watch live replaces Copy terminal command where the runner reports a viewer", async ({
	page,
}) => {
	await mockLiveEventStream(page);
	await page.goto("/");

	await expect(watch(page)).toHaveCount(1);
	await expect(copy(page)).toHaveCount(0);
});

test("My agent's sessions offer it too", async ({ page }) => {
	await mockLiveEventStream(page);
	await page.goto("/agent");

	await expect(watch(page)).toHaveCount(1);
	await expect(copy(page)).toHaveCount(0);
});

test("without a viewer the web is as before: Copy terminal command, no Watch live", async ({
	page,
}) => {
	await mockLiveEventStream(page);
	await mockRunners(page, [withoutRex]);
	await page.goto("/");

	await expect(copy(page)).toHaveCount(1);
	await expect(watch(page)).toHaveCount(0);
});

test("asking shows the daemon's answer, the notice it suggests", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	const requests = await mockOpenView(page);
	await page.goto("/");

	await watch(page).click();
	await expect.poll(() => requests).toEqual(["POST"]);
	stream.publish(answered("opened", "Opened in Rex: AI Hub"));

	await expect(toast(page).getByText("Opened in Rex: AI Hub")).toBeVisible();
});

test("the keybinding asks for the selected session", async ({ page }) => {
	await mockLiveEventStream(page);
	const requests = await mockOpenView(page);
	await page.goto("/");
	await expect(page.getByText("Fix the flaky sync test")).toBeVisible();

	await page.keyboard.press("j");
	await page.keyboard.press("w");

	await expect.poll(() => requests).toEqual(["POST"]);
});

test("a failed answer shows its text and offers to copy the command", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	await mockOpenView(page);
	await page.goto("/");

	await watch(page).click();
	stream.publish(answered("failed", "Rex isn't running"));
	await expect(toast(page).getByText("Rex isn't running")).toBeVisible();
	await toast(page).getByRole("button", { name: "Copy terminal command" }).click();

	await expect.poll(() => clipboard(page)).toBe(command);
});

test("a 409 runner_cannot_open_views falls back to copying the command", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockOpenView(page, { status: 409, code: "runner_cannot_open_views" });
	await page.goto("/");

	await watch(page).click();

	await expect.poll(() => clipboard(page)).toBe(command);
	await expect(toast(page).getByText("Copied. Run it on hub daemon on anna-mbp")).toBeVisible();
	await expect(toast(page).getByText("No viewer on that runner")).toHaveCount(0);
});

test("Watch live on Work in progress, and a failed answer's toast", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	await mockOpenView(page);
	await page.goto("/");
	await watch(page).click();
	stream.publish(answered("failed", "Rex isn't running"));
	await expect(toast(page).getByText("Rex isn't running")).toBeVisible();
	// The action does not squeeze the title into a narrow column.
	const title = await toast(page).getByText("Rex isn't running").boundingBox();
	const button = await toast(page)
		.getByRole("button", { name: "Copy terminal command" })
		.boundingBox();
	expect(title?.width ?? 0).toBeGreaterThan(button?.width ?? Infinity);
	await page.screenshot({ path: screenshotPath("724-watch-live.png"), fullPage: true });
});
