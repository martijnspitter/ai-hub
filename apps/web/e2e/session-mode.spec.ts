// The mode of the session a message was written from, and why a work turn waits (#184): both come from the hub.

import type { components } from "../src/shared/api/schema.gen";
import { expect, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	channel,
	eventOf,
	message,
	messagePosted,
	mockAgentPresence,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockRunners,
	mockServerInfo,
	mockSession,
	mockThread,
	mockThreadSessions,
	mockUsers,
	mockWakeGrants,
	mockWorkStatus,
	thread,
	user,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type ThreadSession = components["schemas"]["ThreadSession"];
type WorkItem = components["schemas"]["WorkItem"];

const dev = channel("dev", "Building the hub with the hub");
const root = message("msg_root", "msg_root", bob, "Run the tests.", "2026-12-01T10:00:00Z");
const note = "Waiting: the harness was denied these commands:\n- Bash: make test\n- Bash: git push";

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockUsers(page, [user(anna), user(bob)]);
});

test("a message from a woken session says whether it was in talk or work mode, live too", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 2, "2026-12-01T10:10:00Z")]);
	const talk = message(
		"msg_talk",
		"msg_root",
		annasAgent,
		"My plan: add a test.",
		"2026-12-01T10:05:00Z",
		{
			harness: "claude-code",
			mode: "talk",
			label: "thread msg_root",
		},
	);
	const work = message(
		"msg_work",
		"msg_root",
		annasAgent,
		"Fixed, PR is up.",
		"2026-12-01T12:10:00Z",
		{
			harness: "claude-code",
			mode: "work",
		},
	);
	const unknown = message(
		"msg_none",
		"msg_root",
		annasAgent,
		"A note from my own terminal.",
		"2026-12-01T14:11:00Z",
		{
			harness: "pi",
		},
	);
	await mockThread(page, thread(root, 3, "2026-12-01T10:11:00Z"), [root, talk, work, unknown]);

	await page.goto("/channels/dev/threads/msg_root");
	const articles = page.getByRole("region", { name: "Thread" }).getByRole("article");
	await expect(articles.nth(1)).toContainText("claude-code · talk mode · thread msg_root");
	await expect(articles.nth(2)).toContainText("claude-code · work mode");
	await expect(articles.nth(3)).toContainText("pi");
	await expect(articles.nth(3)).not.toContainText("mode");
	await page.screenshot({ path: screenshotPath("184-byline-mode.png") });

	// The mode arrives with the event too.
	stream.publish(
		messagePosted(
			1,
			message("msg_live", "msg_root", annasAgent, "Merged.", "2026-12-01T16:20:00.000001Z", {
				harness: "claude-code",
				mode: "work",
			}),
		),
	);
	await expect(articles.last()).toContainText("Merged.");
	await expect(articles.last()).toContainText("claude-code · work mode");
});

const waiting: ThreadSession = {
	id: "ses_1",
	agent: annasAgent,
	thread_id: "msg_root",
	harness: "claude-code",
	resume_id: "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93",
	mode: "work",
	state: "waiting",
	holder: null,
	held_until: null,
	repo: "github.com/acme/web-app",
	runner_id: "run_01jd7k6n9fexbr5q2w8y3zt4hr",
	stop_requested: false,
	note,
	created_at: "2026-12-01T10:31:00Z",
	updated_at: "2026-12-01T10:33:40Z",
};

test("the cockpit shows why a work session waits, and clears it when the session moves on", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await mockAgentPresence(page, () => "idle");
	await mockRunners(page, []);
	await mockThreadSessions(page, [waiting]);
	await mockWakeGrants(page);

	await page.goto("/sessions");
	const sessions = page.getByRole("list", { name: "Sessions" });
	await expect(sessions).toContainText("claude-code · work mode");
	await expect(sessions.getByTestId("session-note")).toContainText("denied these commands");
	await expect(sessions.getByTestId("session-note")).toContainText("- Bash: make test");
	await page.screenshot({ path: screenshotPath("184-cockpit-note.png") });

	// Held again for the next turn, without a note: gone.
	stream.publish(
		eventOf(
			{
				seq: 1,
				id: "evt_1",
				occurred_at: "2026-12-01T10:40:00Z",
				actor: annasAgent,
				subject: "thread_session:ses_1",
			},
			"thread_session.held",
			{
				session_id: "ses_1",
				agent_id: annasAgent.id,
				holder: "hub-daemon@anna-mbp/4711",
				held_until: new Date(Date.now() + 120_000).toISOString(),
				state: "working",
			},
		),
	);
	await expect(sessions).toContainText("working");
	await expect(sessions.getByTestId("session-note")).toHaveCount(0);
});

test("the work overview shows the note of a waiting session", async ({ page }) => {
	await mockLiveEventStream(page);
	const item: WorkItem = {
		id: "ses_1",
		kind: "session",
		section: "agent",
		state: "waiting_on_person",
		title: "Run the tests",
		thread_id: "msg_root",
		channel_id: "spc_dev",
		channel_name: "dev",
		repo: "github.com/acme/web-app",
		mode: "work",
		harness: "claude-code",
		since: new Date(Date.now() - 5 * 60_000).toISOString(),
		who: [],
		ask_id: null,
		session_id: "ses_1",
		stoppable: true,
		stop_requested: false,
		note,
		status: null,
	};
	await mockWorkStatus(page, () => [item]);
	await page.goto("/");
	const card = page
		.getByRole("region", { name: "Anna's agent's sessions" })
		.getByRole("listitem")
		.first();
	await expect(card).toContainText("work mode");
	await expect(card.getByTestId("session-note")).toContainText("- Bash: git push");
});
