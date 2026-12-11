// "Acted before saying what it would do" (#632, the web part of #608): a quiet note on a session of your own agent in
// Work in progress, the thread Overview's Agents line and My agent's sessions, a count per agent, and live from
// `thread_session.acted_before_saying`. The fact and the tool only (ADR-0012).

import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	channel,
	eventOf,
	message,
	mockAgentPresence,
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

type ThreadSession = components["schemas"]["ThreadSession"];
type WorkItem = components["schemas"]["WorkItem"];

const noteText = "acted before saying what it would do";
const base: ThreadSession = {
	id: "ses_1",
	agent: annasAgent,
	thread_id: "msg_root",
	harness: "pi",
	resume_id: "3f0c2a8e",
	mode: "work",
	state: "working",
	holder: "hub-daemon@anna-mbp/1",
	held_until: "2099-12-01T10:35:00Z",
	repo: null,
	runner_id: null,
	stop_requested: false,
	created_at: "2026-12-01T10:31:00Z",
	updated_at: "2026-12-01T10:33:40Z",
};
const acted: ThreadSession = { ...base, acted_before_saying: 2, acted_before_saying_tool: "Edit" };
const quiet: ThreadSession = { ...base, id: "ses_2", thread_id: "msg_other" };
const ended: ThreadSession = {
	...base,
	id: "ses_3",
	thread_id: "msg_old",
	state: "ended",
	holder: null,
	held_until: null,
	acted_before_saying: 4,
	acted_before_saying_tool: "Bash",
};

const item = (session: ThreadSession, title: string): WorkItem => ({
	id: session.id,
	kind: "session",
	section: "agent",
	state: "working",
	title,
	thread_id: session.thread_id,
	channel_id: "spc_dev",
	channel_name: "dev",
	repo: null,
	mode: "work",
	harness: "pi",
	since: new Date(Date.now() - 12 * 60_000).toISOString(),
	who: [],
	ask_id: null,
	session_id: session.id,
	stoppable: true,
	stop_requested: false,
	status: null,
});

const actedEvent = (seq: number, sessionId: string, tool: string) =>
	eventOf(
		{
			seq,
			id: `evt_${seq}`,
			occurred_at: "2026-12-01T10:40:00Z",
			actor: annasAgent,
			subject: `thread_session:${sessionId}`,
		},
		"thread_session.acted_before_saying",
		{ session_id: sessionId, agent_id: annasAgent.id, thread_id: "msg_root", tool },
	);

const notes = (page: Page) => page.getByTestId("acted-note");

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockUsers(page, [user(anna), user(bob)]);
	await mockChannels(page, []);
	await mockAgentPresence(page, () => "idle");
	await mockRunners(page, []);
	await mockWakeGrants(page);
});

test("Work in progress notes a session that acted first, with the tool on hover, and nothing for one that did not", async ({
	page,
}) => {
	await mockLiveEventStream(page);
	await mockThreadSessions(page, [acted, quiet]);
	await mockWorkStatus(page, () => [
		item(acted, "Fix the sync test"),
		item(quiet, "Tidy the docs"),
	]);
	await page.goto("/");

	await expect(page.getByText("Tidy the docs")).toBeVisible();
	await expect(notes(page)).toHaveCount(1);
	await expect(notes(page)).toHaveText(noteText);
	await expect(notes(page)).toHaveAttribute("title", "First action: Edit");
	const card = page.getByRole("listitem").filter({ hasText: "Tidy the docs" });
	await expect(card.getByText(noteText)).toHaveCount(0);
});

test("a live event adds the note without reading the work again", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	await mockThreadSessions(page, [quiet, { ...base }]);
	let reads = 0;
	await mockWorkStatus(page, () => {
		reads += 1;
		return [item(base, "Fix the sync test")];
	});
	await page.goto("/");
	await expect(page.getByText("Fix the sync test")).toBeVisible();
	await expect(notes(page)).toHaveCount(0);
	const readsBefore = reads;

	stream.publish(actedEvent(1, "ses_1", "Write"));
	await expect(notes(page)).toHaveText(noteText);
	await expect(notes(page)).toHaveAttribute("title", "First action: Write");
	expect(reads).toBe(readsBefore);
});

test("the thread Overview's Agents line notes your agent's session, not another person's", async ({
	page,
}) => {
	await mockLiveEventStream(page);
	const dev = channel("dev");
	const root = message("msg_root", "msg_root", annasAgent, "Plan", "2026-12-01T10:05:00Z");
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 0, root.created_at)]);
	await mockThread(page, thread(root, 0, root.created_at), [root]);
	await mockThreadSessions(page, [acted]);
	await mockThreadOverview(page, "msg_root", () =>
		overviewOf("msg_root", {
			agents: [
				{
					agent: annasAgent,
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
	await panel.getByRole("button", { name: "Agents: 1" }).click();
	const popover = page.getByRole("dialog");
	await expect(popover.getByText("Anna's agent is working…")).toBeVisible();
	await expect(popover.getByTestId("acted-note")).toHaveText(noteText);
	await expect(popover.getByTestId("acted-note")).toHaveAttribute("title", "First action: Edit");
});

test("My agent counts the open sessions that acted first; ended ones drop out", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await mockThreadSessions(page, [acted, quiet, ended]);
	await page.goto("/agent");

	const count = page.getByTestId("acted-count");
	await expect(count).toContainText("1 of 2 open sessions acted before saying what they would do");
	await expect(count).toContainText("turns: 2");
	await expect(count).toContainText("Ended sessions aren't counted");
	await expect(notes(page)).toHaveCount(2);

	stream.publish(actedEvent(1, "ses_2", "Bash"));
	await expect(count).toContainText("2 of 2 open sessions");
	await expect(count).toContainText("turns: 3");
});

test("My agent says none acted first when none did", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockThreadSessions(page, [quiet]);
	await page.goto("/agent");

	await expect(page.getByTestId("acted-count")).toContainText("No open session acted");
	await expect(notes(page)).toHaveCount(0);
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`Work in progress and My agent with the note (${theme})`, async ({ page }) => {
		await mockLiveEventStream(page);
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await mockThreadSessions(page, [acted, quiet]);
		await mockWorkStatus(page, () => [
			item(acted, "Fix the sync test"),
			item(quiet, "Tidy the docs"),
		]);
		await page.goto("/");
		await expect(notes(page)).toHaveText(noteText);
		await page.screenshot({
			path: screenshotPath(`632-acted-work-${theme}.png`),
			fullPage: true,
		});

		await page.goto("/agent");
		await expect(page.getByTestId("acted-count")).toBeVisible();
		await page.screenshot({
			path: screenshotPath(`632-acted-agent-${theme}.png`),
			fullPage: true,
		});
	});
}
