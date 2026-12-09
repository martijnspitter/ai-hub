// The thread panel says where the thread stands (#390): agents at work, what it waits on, pull requests and issues,
// participants and activity, from `get_thread_overview`, kept fresh by the events of the thread.
import { expect, type Page, test } from "./fixtures";
import {
	activityChanged,
	annasAgent,
	askAnsweredPayload,
	askCreatedPayload,
	bob,
	channel,
	handoffRequestedPayload,
	hubEvent,
	message,
	messagePosted,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	mockThreadOverview,
	overviewOf,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";
import { quietPeriod } from "./settle";

const dev = channel("dev", "Building the hub with the hub");
const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"## Plan for #390\n\nThe panel shows where the thread stands.",
	"2026-12-01T10:05:00Z",
	{ harness: "claude-code", label: "#390 thread panel" },
);
const reply = message("msg_reply", "msg_root", bob, "Looks good to me.", "2026-12-01T10:30:00Z");
const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;

const panel = (page: Page) => page.getByRole("complementary", { name: "Overview" });

type Overview = ReturnType<typeof overviewOf>;

async function open(page: Page, overview: { current: Overview }) {
	const stream = await mockLiveEventStream(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 1, reply.created_at)]);
	await mockThread(page, thread(root, 1, reply.created_at), [root, reply]);
	const requests = await mockThreadOverview(page, "msg_root", () => overview.current);
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/channels/dev/threads/msg_root");
	return { stream, requests };
}

const asking = {
	kind: "ask" as const,
	id: "ask_1",
	title: "May I merge #12 now that CI is green?",
	state: "open",
	who: [anna],
	since: "2026-12-01T10:30:00Z",
};

test("an empty thread says what is missing in each section, Summary included", async ({ page }) => {
	await open(page, { current: overviewOf("msg_root") });

	await expect(panel(page).getByText("No agent is working on this thread.")).toBeVisible();
	await expect(panel(page).getByText("Nothing is waiting on anyone.")).toBeVisible();
	await expect(panel(page).getByText("No pull requests or issues yet.")).toBeVisible();
	await expect(panel(page).getByText("Nobody has written here yet.")).toBeVisible();
	await expect(panel(page).getByText("Nothing has happened here yet.")).toBeVisible();
	await expect(panel(page).getByText(/An agent fills this in as the work moves/)).toBeVisible();
	await expect(panel(page).getByText(/No topics yet/)).toBeVisible();
	// The old sections are gone, not kept beside the new ones.
	await expect(panel(page).getByText("Session log")).toHaveCount(0);
	await expect(panel(page).getByText("Linked items")).toHaveCount(0);
});

test("the panel updates live when a session starts, an ask is answered and a PR is linked", async ({
	page,
}) => {
	const overview = { current: overviewOf("msg_root") };
	const { stream, requests } = await open(page, overview);
	await expect(panel(page).getByText("No agent is working on this thread.")).toBeVisible();
	// Read once when the panel opened, and not again without an event.
	await quietPeriod(page);
	expect(requests).toHaveLength(1);

	// A session starts.
	overview.current = overviewOf("msg_root", {
		agents: [
			{
				agent: annasAgent,
				state: "working",
				runner_offline: false,
				since: "2026-12-01T10:35:00Z",
			},
		],
	});
	stream.publish(activityChanged(1, "msg_root", annasAgent, "working", "2026-12-01T10:35:00Z"));
	await expect(panel(page).getByText("Anna's agent is working…")).toBeVisible();

	// An ask is asked, then answered.
	overview.current = overviewOf("msg_root", { waiting_on: [asking] });
	stream.publish(
		hubEvent(2, "ask.created", "thread:msg_root", askCreatedPayload("ask_1", "msg_root")),
	);
	await expect(panel(page).getByText("May I merge #12 now that CI is green?")).toBeVisible();
	await expect(panel(page).getByText(/Waiting on Anna · since/)).toBeVisible();

	overview.current = overviewOf("msg_root", {
		activity: {
			items: [
				{
					type: "ask_answered",
					at: "2026-12-01T10:40:00Z",
					actor: anna,
					subject_id: "ask_1",
					title: "May I merge #12 now that CI is green?",
				},
			],
			more: false,
		},
	});
	stream.publish(hubEvent(3, "ask.answered", "ask:ask_1", askAnsweredPayload("ask_1")));
	await expect(panel(page).getByText("Nothing is waiting on anyone.")).toBeVisible();
	await expect(
		panel(page).getByText("Anna answered: May I merge #12 now that CI is green?"),
	).toBeVisible();

	// A pull request is linked: its state is unknown until a card says.
	overview.current = overviewOf("msg_root", {
		references: [
			{
				kind: "either",
				repo: "acme/web-app",
				number: 12,
				url: "https://github.com/acme/web-app/pull/12",
				label: "acme/web-app#12",
				state: "unknown",
			},
		],
	});
	stream.publish(
		messagePosted(
			4,
			message("msg_link", "msg_root", annasAgent, "PR: acme/web-app#12", "2026-12-01T10:45:00Z"),
		),
	);
	const reference = panel(page).getByRole("listitem").filter({ hasText: "acme/web-app#12" });
	await expect(reference).toContainText("State unknown");

	overview.current = overviewOf("msg_root", {
		references: [
			{
				kind: "pull_request",
				repo: "acme/web-app",
				number: 12,
				url: "https://github.com/acme/web-app/pull/12",
				label: "acme/web-app#12",
				title: "Retry migration",
				state: "merged",
			},
		],
	});
	stream.publish(
		messagePosted(
			5,
			message("msg_card", "msg_root", annasAgent, "Merged.", "2026-12-01T10:50:00Z"),
		),
	);
	await expect(reference).toContainText("Merged");
	await expect(reference).toContainText("Retry migration");
});

test("a burst of events is one read", async ({ page }) => {
	const overview = { current: overviewOf("msg_root") };
	const { stream, requests } = await open(page, overview);
	await expect(panel(page).getByText("Nothing is waiting on anyone.")).toBeVisible();
	expect(requests).toHaveLength(1);

	stream.publish(
		hubEvent(1, "ask.created", "thread:msg_root", askCreatedPayload("ask_1", "msg_root")),
	);
	stream.publish(hubEvent(2, "ask.answered", "thread:msg_root", askAnsweredPayload("ask_1")));
	stream.publish(
		hubEvent(3, "handoff.requested", "thread:msg_root", handoffRequestedPayload("msg_root")),
	);
	await expect.poll(() => requests.length).toBe(2);
	await quietPeriod(page);
	expect(requests).toHaveLength(2);

	// Another thread's event is not this panel's business.
	stream.publish(
		hubEvent(4, "ask.created", "thread:msg_other", askCreatedPayload("ask_2", "msg_other")),
	);
	await quietPeriod(page);
	expect(requests).toHaveLength(2);
});

test("a section folds, and stays folded after a reload", async ({ page }) => {
	await open(page, {
		current: overviewOf("msg_root", { waiting_on: [asking] }),
	});
	const fold = panel(page).getByRole("button", { name: "Fold or open Waiting on" });
	await expect(fold).toHaveAttribute("aria-expanded", "true");
	await expect(panel(page).getByText("May I merge #12 now that CI is green?")).toBeVisible();

	await fold.click();
	await expect(fold).toHaveAttribute("aria-expanded", "false");
	await expect(panel(page).getByText("May I merge #12 now that CI is green?")).toHaveCount(0);

	await page.reload();
	await expect(
		panel(page).getByRole("button", { name: "Fold or open Waiting on" }),
	).toHaveAttribute("aria-expanded", "false");
	await expect(panel(page).getByText("May I merge #12 now that CI is green?")).toHaveCount(0);
	await expect(panel(page).getByText("No agent is working on this thread.")).toBeVisible();
});

test("show more asks for more activity, until the hub has no more", async ({ page }) => {
	const entry = (n: number) => ({
		type: "reference_linked" as const,
		at: `2026-12-01T10:${String(10 + n).padStart(2, "0")}:00Z`,
		subject_id: `msg_${n}`,
		title: `Link ${n}`,
	});
	const requests = await (async () => {
		await open(page, { current: overviewOf("msg_root") });
		return mockThreadOverview(page, "msg_root", (limit) =>
			overviewOf("msg_root", {
				activity: {
					items: Array.from({ length: Math.min(limit, 30) }, (_, i) => entry(i)),
					more: limit < 30,
				},
			}),
		);
	})();
	await page.reload();
	await expect(panel(page).getByText("Link 0 was linked")).toBeVisible();
	const showMore = panel(page).getByRole("button", { name: "Show more" });
	await expect(showMore).toBeVisible();
	expect(requests.at(-1)).toBe(20);

	await showMore.click();
	await expect(panel(page).getByText("Link 29 was linked")).toBeVisible();
	expect(requests.at(-1)).toBe(40);
	await expect(showMore).toHaveCount(0);
});

test("a linked item's activity jumps to its message", async ({ page }) => {
	await open(page, {
		current: overviewOf("msg_root", {
			activity: {
				items: [
					{
						type: "reference_linked",
						at: "2026-12-01T10:45:00Z",
						actor: annasAgent,
						subject_id: "msg_reply",
						title: "acme/web-app#12",
					},
				],
				more: false,
			},
		}),
	});
	await panel(page).getByRole("button", { name: "Show the message" }).click();
	await expect(page).toHaveURL(/\/threads\/msg_root\?message=msg_reply$/);
});

test("Add someone starts a mention in the reply box", async ({ page }) => {
	await open(page, { current: overviewOf("msg_root", { participants: [annasAgent, bob] }) });
	await expect(panel(page).getByRole("listitem").filter({ hasText: "Bob" })).toHaveCount(1);

	await panel(page).getByRole("button", { name: "Add someone" }).click();
	const composer = page.getByRole("combobox").last();
	await expect(composer).toHaveValue("@");
	await expect(composer).toBeFocused();
});

test("a failed read says so and tries again", async ({ page }) => {
	const state = { failing: true };
	const stream = await mockLiveEventStream(page);
	void stream;
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 1, reply.created_at)]);
	await mockThread(page, thread(root, 1, reply.created_at), [root, reply]);
	await mockThreadOverview(page, "msg_root", () =>
		state.failing ? "failed" : overviewOf("msg_root"),
	);
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/channels/dev/threads/msg_root");

	await expect(panel(page).getByText("Couldn't load where this thread stands.")).toBeVisible();
	state.failing = false;
	await panel(page).getByRole("button", { name: "Try again" }).click();
	await expect(panel(page).getByText("No agent is working on this thread.")).toBeVisible();
});

const themes = ["light", "dark", "high-contrast"] as const;
for (const theme of themes) {
	test(`a busy thread in ${theme}`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await open(page, {
			current: overviewOf("msg_root", {
				topics: {
					counts: { total: 4, done: 1, in_progress: 1, not_started: 0, stuck: 0, waiting: 1 },
					items: [
						{
							kind: "ask",
							title: "May I merge #12 now that CI is green?",
							bucket: "waiting",
							state: "open",
							who: [anna],
							id: "ask_1",
							message_id: "msg_reply",
						},
						{
							kind: "open_point",
							title: "Wording",
							bucket: "in_progress",
							state: "in_progress",
							who: [],
							id: "msg_review",
						},
						{
							kind: "reference",
							title: "acme/web-app#12",
							bucket: "done",
							state: "merged",
							who: [],
							id: "msg_9",
						},
						{
							kind: "mystery" as never,
							title: "Odd one",
							bucket: "parked" as never,
							state: "?",
							who: [],
							id: "x_1",
						},
					],
				},
				agents: [
					{
						agent: annasAgent,
						state: "working",
						runner_offline: false,
						since: "2026-12-01T10:35:00Z",
						queued_count: 2,
						queued_message_ids: ["msg_a", "msg_b"],
					},
				],
				waiting_on: [asking, { ...asking, kind: "handoff", id: "hnd_1", title: "Fix CI", who: [] }],
				references: [
					{
						kind: "pull_request",
						repo: "acme/web-app",
						number: 12,
						url: "https://github.com/acme/web-app/pull/12",
						label: "acme/web-app#12",
						title: "Retry migration",
						state: "open",
					},
					{
						kind: "either",
						repo: "acme/web-app",
						number: 7,
						url: "https://github.com/acme/web-app/issues/7",
						label: "acme/web-app#7",
						state: "unknown",
					},
				],
				participants: [annasAgent, bob],
				overview: {
					version: 3,
					status: "running",
					agent_status: "running",
					goal: "The Overview shows where the thread stands",
					decisions: [
						{ text: "Reuse the jump action", message_id: "msg_review" },
						{ text: "No editor in the Overview" },
					],
					open_points: [
						{
							text: "Wording of the empty line",
							state: "in_progress",
							owner: anna,
						},
						{ text: "Colours in high contrast", state: "stuck" },
					],
					steps: [
						{ title: "Names", state: "done" },
						{ title: "Layout", state: "working" },
					],
					updated_at: "2026-12-01T10:36:00Z",
					updated_by: annasAgent,
				},
				activity: {
					items: [
						{
							type: "ask_asked",
							at: "2026-12-01T10:30:00Z",
							actor: annasAgent,
							subject_id: "ask_1",
							title: asking.title,
						},
					],
					more: true,
				},
			}),
		});
		await expect(panel(page).getByText("Anna's agent is working…")).toBeVisible();
		await expect(panel(page).getByText("Anna has it")).toBeVisible();
		await page.screenshot({ path: screenshotPath(`390-thread-panel-${theme}.png`) });
	});
}

test("the Summary says where the thread stands, and Decisions shows the Overview's decisions that jump, points with state and owner, steps, an unknown state as open (#548)", async ({
	page,
}) => {
	await open(page, {
		current: overviewOf("msg_root", {
			overview: {
				version: 2,
				status: "blocked",
				agent_status: "blocked",
				goal: "Show where the thread stands",
				decisions: [
					{ text: "Reuse the jump action", message_id: "msg_root" },
					{ text: "No editor" },
				],
				open_points: [
					{ text: "Wording", state: "in_progress", owner: anna },
					{ text: "Parked idea", state: "paused" as never },
				],
				steps: [{ title: "Schema", state: "done" }],
				updated_at: "2026-12-01T10:30:00Z",
				updated_by: annasAgent,
			},
		}),
	});
	// The Summary (#549) says where the thread stands; the card's decisions and points are the Decisions section.
	const summary = panel(page).locator('[data-section="summary"]');
	await expect(summary.getByText("Blocked")).toBeVisible();
	await expect(summary.getByText("Show where the thread stands")).toBeVisible();
	const decisions = panel(page).locator('[data-section="decisions"]');
	await expect(decisions.getByText("In progress")).toBeVisible();
	await expect(decisions.getByText("Anna has it")).toBeVisible();
	await expect(decisions.getByText(/Updated .* by Anna's agent/)).toBeVisible();
	await expect(decisions.getByText("Open", { exact: true })).toBeVisible();
	await expect(decisions.getByText("Schema")).toBeVisible();
	await expect(decisions.getByText("An agent fills this in as the work moves")).toHaveCount(0);

	// Only the decision that names a message has a jump.
	await expect(decisions.getByRole("button", { name: "Show where it was decided" })).toHaveCount(1);
	await decisions.getByRole("button", { name: "Show where it was decided" }).click();
	await expect(page).toHaveURL(/message=msg_root/);
});

test("a thread.overview_updated event updates the Overview live, and its Activity says who set what (#548)", async ({
	page,
}) => {
	const overview = { current: overviewOf("msg_root") };
	const { stream } = await open(page, overview);
	await expect(panel(page).getByText(/An agent fills this in as the work moves/)).toBeVisible();

	overview.current = overviewOf("msg_root", {
		overview: {
			version: 1,
			status: "blocked",
			agent_status: "blocked",
			goal: "Move staging to the new region",
			decisions: [],
			open_points: [{ text: "Waiting on the staging DB", state: "stuck" }],
			steps: [],
			updated_at: "2026-12-01T10:40:00Z",
			updated_by: annasAgent,
		},
		activity: {
			items: [
				{
					type: "overview_updated",
					at: "2026-12-01T10:40:00Z",
					actor: annasAgent,
					subject_id: "msg_root",
					title: "waiting on the staging DB",
					state: "blocked",
				},
			],
			more: false,
		},
	});
	stream.publish(
		hubEvent(1, "thread.overview_updated", "thread:msg_root", {
			thread_id: "msg_root",
			version: 1,
			updated_by: "agt_anna",
			status: "blocked",
		}),
	);

	const summary = panel(page).locator('[data-section="summary"]');
	await expect(summary.getByText("Move staging to the new region")).toBeVisible();
	await expect(summary.getByText("Blocked")).toBeVisible();
	await expect(
		panel(page).getByText("Anna's agent set blocked: waiting on the staging DB"),
	).toBeVisible();
});

test("an open point's topic carries the thread id and doesn't jump to a message (#600)", async ({
	page,
}) => {
	await open(page, {
		current: overviewOf("msg_root", {
			topics: {
				counts: { total: 1, done: 0, in_progress: 1, not_started: 0, stuck: 0, waiting: 0 },
				items: [
					{
						kind: "open_point",
						title: "Wording",
						bucket: "in_progress",
						state: "in_progress",
						who: [],
						id: "msg_root",
					},
				],
			},
		}),
	});
	const progress = panel(page).locator('[data-section="progress"]');
	await expect(progress.getByText("Wording")).toBeVisible();
	await expect(progress.getByRole("button", { name: "Show the message" })).toHaveCount(0);
});

test("the Progress says how many topics there are and how far each is; a row jumps to its message (#278)", async ({
	page,
}) => {
	await open(page, {
		current: overviewOf("msg_root", {
			topics: {
				counts: { total: 3, done: 1, in_progress: 0, not_started: 0, stuck: 1, waiting: 1 },
				items: [
					{
						kind: "ask",
						title: "May I merge?",
						bucket: "waiting",
						state: "open",
						who: [anna],
						id: "ask_1",
						message_id: "msg_reply",
					},
					{
						kind: "handoff",
						title: "Fix CI",
						bucket: "stuck",
						state: "failed",
						who: [],
						id: "hnd_1",
					},
					{ kind: "step", title: "Plan", bucket: "done", state: "done", who: [], id: "msg_root" },
				],
			},
		}),
	});
	const progress = panel(page).locator('[data-section="progress"]');
	await expect(progress.getByText("3 topics · 1 done · 1 stuck · 1 waiting")).toBeVisible();
	await expect(progress.getByText("May I merge?")).toBeVisible();
	// Only the rows that name a message jump: an open point's or step's id is the thread's (#600).
	await expect(progress.getByRole("button", { name: "Show the message" })).toHaveCount(1);
	await progress.getByRole("button", { name: "Show the message" }).first().click();
	await expect(page).toHaveURL(/message=msg_reply/);
});
