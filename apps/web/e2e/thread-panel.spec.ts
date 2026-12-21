// The thread panel says where the thread stands (#390, #652): a head (status, `Agents: n`, `Waiting on you: n`, people,
// goal) and the sections Progress and Links, from `get_thread_overview`, kept fresh by the events of the thread.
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
import { animationsDone, quietPeriod, readsSettled } from "./settle";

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

const askTopic = {
	kind: "ask" as const,
	title: asking.title,
	bucket: "waiting" as const,
	state: "open",
	who: [anna],
	id: "ask_1",
	message_id: "msg_reply",
};

const topicsOf = (items: Overview["topics"]["items"]): Overview["topics"] => ({
	items,
	counts: { total: items.length, done: 0, in_progress: 0, not_started: 0, stuck: 0, waiting: 0 },
});

test("an empty thread hides its sections and says so in one line; the head says what is missing", async ({
	page,
}) => {
	await open(page, { current: overviewOf("msg_root") });

	await expect(
		panel(page).getByText(
			"Nothing to track yet: asks, handoffs, open points and links show up here.",
		),
	).toBeVisible();
	await expect(panel(page).getByText("Agents: 0")).toBeVisible();
	await expect(panel(page).getByRole("button", { name: "Agents: 0" })).toHaveCount(0);
	await expect(panel(page).getByText(/Waiting on you/)).toHaveCount(0);
	await expect(panel(page).getByText(/No goal yet/)).toBeVisible();
	await expect(panel(page).locator("[data-section]:not([data-section=summary])")).toHaveCount(0);
	// The sections it lost, and the old ones before them.
	for (const gone of ["Decisions", "Waiting on", "Participants", "Activity", "Agents at work"]) {
		await expect(panel(page).getByText(gone, { exact: true })).toHaveCount(0);
	}
	await expect(panel(page).getByText("Session log")).toHaveCount(0);
	await expect(panel(page).getByText("Linked items")).toHaveCount(0);
});

test("the head is the panel's name, not the thread's title", async ({ page }) => {
	await open(page, { current: overviewOf("msg_root") });

	await expect(panel(page).locator('[data-item="title"]')).toHaveText("Overview");
	await expect(panel(page).getByText("Plan for #390")).toHaveCount(0);
});

test("the panel never asks for the activity", async ({ page }) => {
	const { requests } = await open(page, { current: overviewOf("msg_root") });
	await expect(panel(page).getByText("Agents: 0")).toBeVisible();

	expect(requests.length).toBeGreaterThan(0);
	expect(requests.every((limit) => limit === 0)).toBe(true);
});

test("the panel updates live when a session starts, an ask is answered and a PR is linked", async ({
	page,
}) => {
	const overview = { current: overviewOf("msg_root") };
	const { stream, requests } = await open(page, overview);
	await expect(panel(page).getByText("Agents: 0")).toBeVisible();
	// Read once when the panel opened, and not again without an event.
	await quietPeriod(page);
	expect(requests).toHaveLength(1);

	// A session starts: the tag counts it and its popover says what it does.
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
	await panel(page).getByRole("button", { name: "Agents: 1" }).click();
	await expect(page.getByText("Anna's agent is working…")).toBeVisible();
	await page.keyboard.press("Escape");

	// An ask is asked: it is a topic, says who it waits on and waits on me.
	overview.current = overviewOf("msg_root", {
		waiting_on: [asking],
		topics: topicsOf([askTopic]),
	});
	stream.publish(
		hubEvent(2, "ask.created", "thread:msg_root", askCreatedPayload("ask_1", "msg_root")),
	);
	await expect(panel(page).getByText("May I merge #12 now that CI is green?")).toBeVisible();
	await expect(panel(page).getByText(/Waiting on Anna · since/)).toBeVisible();
	await expect(panel(page).getByText("Waiting on you: 1")).toBeVisible();

	// It is answered: no topic, and nothing waits on me.
	overview.current = overviewOf("msg_root");
	stream.publish(hubEvent(3, "ask.answered", "ask:ask_1", askAnsweredPayload("ask_1")));
	await expect(panel(page).getByText("Waiting on you")).toHaveCount(0);
	await expect(panel(page).getByText("May I merge #12 now that CI is green?")).toHaveCount(0);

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
	// Its reference tag without a state part while the state is unknown (#729).
	await expect(reference.locator("[data-reference-tag]")).toBeVisible();
	await expect(reference.locator("[data-reference-state]")).toHaveCount(0);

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
	await expect(panel(page).getByText("Agents: 0")).toBeVisible();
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

test("Progress folds, shows its counts and bar under its title, and stays folded after a reload", async ({
	page,
}) => {
	await open(page, {
		current: overviewOf("msg_root", {
			waiting_on: [asking],
			topics: {
				items: [askTopic],
				counts: { total: 1, done: 0, in_progress: 0, not_started: 0, stuck: 0, waiting: 1 },
			},
		}),
	});
	const fold = panel(page).getByRole("button", { name: "Fold or open Progress" });
	await expect(fold).toHaveAttribute("aria-expanded", "true");
	await expect(panel(page).getByText("May I merge #12 now that CI is green?")).toBeVisible();
	await expect(panel(page).locator('[data-glance="progress"]')).toHaveCount(0);

	await fold.click();
	await expect(fold).toHaveAttribute("aria-expanded", "false");
	await expect(panel(page).getByText("May I merge #12 now that CI is green?")).toHaveCount(0);
	const glance = panel(page).locator('[data-glance="progress"]');
	await expect(glance).toContainText("1 topic · 1 waiting");

	// The counts and the bar are under the header, full width, not squeezed beside "Progress".
	const header = await fold.boundingBox();
	const below = await glance.boundingBox();
	const column = await panel(page).locator('[data-section="progress"]').boundingBox();
	expect(header && below && column).toBeTruthy();
	if (header && below && column) {
		expect(below.y).toBeGreaterThanOrEqual(header.y + header.height - 1);
		expect(below.width).toBeGreaterThan(column.width - 8);
	}

	await page.reload();
	await expect(panel(page).getByRole("button", { name: "Fold or open Progress" })).toHaveAttribute(
		"aria-expanded",
		"false",
	);
	await expect(panel(page).getByText("May I merge #12 now that CI is green?")).toHaveCount(0);
});

test("Waiting on you appears only when something waits on me, and jumps to its message", async ({
	page,
}) => {
	await open(page, {
		current: overviewOf("msg_root", {
			waiting_on: [
				asking,
				{ ...asking, id: "hnd_1", kind: "handoff", title: "Fix CI", who: [bob] },
			],
			topics: topicsOf([
				askTopic,
				{ ...askTopic, kind: "handoff", id: "hnd_1", title: "Fix CI", who: [bob] },
			]),
		}),
	});
	const tag = panel(page).getByRole("button", { name: "Waiting on you: 1" });
	await expect(tag).toBeVisible();
	await tag.click();
	await expect(page).toHaveURL(/message=msg_reply/);
});

test("nothing waits on me when the ask is Bob's: no tag, but the row says who it waits on", async ({
	page,
}) => {
	await open(page, {
		current: overviewOf("msg_root", {
			waiting_on: [{ ...asking, who: [bob] }],
			topics: topicsOf([{ ...askTopic, who: [bob] }]),
		}),
	});
	await expect(panel(page).getByText(/Waiting on Bob · since/)).toBeVisible();
	await expect(panel(page).getByText(/Waiting on you/)).toHaveCount(0);
});

test("people are avatars with their names on hover; more than eight is +n with a popover; Add someone starts a mention", async ({
	page,
}) => {
	const guests = Array.from({ length: 9 }, (_, i) => ({
		type: "user" as const,
		id: `usr_g${i}`,
		handle: `guest${i}`,
		display_name: `Guest ${i}`,
	}));
	await open(page, {
		current: overviewOf("msg_root", { participants: [annasAgent, bob, ...guests] }),
	});
	const people = panel(page).getByRole("list", { name: "People" });
	// Eight avatars (each named for assistive technology) and the rest behind +3.
	await expect(people.getByRole("button", { name: /^(Bob|Guest)/ })).toHaveCount(7);
	await expect(people.getByRole("link", { name: /Anna's agent/ })).toHaveCount(1);
	await people.getByRole("button", { name: /^Bob/ }).hover();
	await expect(page.getByText("Bob @bob", { exact: true })).toBeVisible();

	const more = panel(page).getByRole("button", { name: "3 more people" });
	await expect(more).toHaveText("+3");
	await more.click();
	await expect(page.getByText("Guest 8")).toBeVisible();
	await expect(page.getByText("Guest 6")).toHaveCount(1);
	await page.keyboard.press("Escape");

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
	const requests = await mockThreadOverview(page, "msg_root", () =>
		state.failing ? "failed" : overviewOf("msg_root"),
	);
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/channels/dev/threads/msg_root");

	await expect(panel(page).getByText("Couldn't load where this thread stands.")).toBeVisible();
	// Two reads, and then nothing: the panel's, and the one the thread's link tags make when the panel's has nothing to
	// show after a pause (#864). Both fail. Wait for the second before the hub recovers: it would otherwise answer the
	// second one, the panel would fill by itself and "Try again" be gone under a slow runner's click (#869). A read that
	// repeats (the loop this guards against) is more than two.
	await expect.poll(() => requests.length).toBe(2);
	await readsSettled(page);
	await quietPeriod(page);
	expect(requests).toHaveLength(2);
	await expect(panel(page).getByText("Couldn't load where this thread stands.")).toBeVisible();
	state.failing = false;
	await panel(page).getByRole("button", { name: "Try again" }).click();
	await expect(panel(page).getByText("Agents: 0")).toBeVisible();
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
							kind: "open_point",
							title: "Wording",
							bucket: "in_progress",
							state: "in_progress",
							who: [],
							id: "msg_review",
						},
						askTopic,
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
					decisions: [],
					open_points: [],
					steps: [],
				},
			}),
		});
		await expect(panel(page).getByText("Agents: 1")).toBeVisible();
		await expect(panel(page).getByText("Waiting on you: 1")).toBeVisible();
		await expect(panel(page).getByText("Odd one")).toBeVisible();
		// Links are the pull requests' and issues' one place: Progress has no row for them.
		await expect(
			panel(page).locator('[data-section="progress"]').getByText("acme/web-app#12"),
		).toHaveCount(0);
		await expect(
			panel(page).locator('[data-section="references"] [data-reference-title]'),
		).toBeVisible();
		await page.screenshot({ path: screenshotPath(`390-thread-panel-${theme}.png`) });
	});
}

test("the head says where the thread stands, and a thread.overview_updated event updates it live (#548)", async ({
	page,
}) => {
	const overview = { current: overviewOf("msg_root") };
	const { stream } = await open(page, overview);
	await expect(panel(page).getByText("No goal yet: the agent sets it")).toBeVisible();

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
		topics: topicsOf([
			{
				kind: "open_point",
				title: "Waiting on the staging DB",
				bucket: "stuck",
				state: "stuck",
				who: [],
				id: "msg_root",
			},
		]),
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
	// The open point is a Progress topic now; there is no Decisions section for it.
	await expect(
		panel(page).locator('[data-section="progress"]').getByText("Waiting on the staging DB"),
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

test("Progress counts its topics without the pull requests, puts what waits first, and a row jumps to its message (#278, #652)", async ({
	page,
}) => {
	await open(page, {
		current: overviewOf("msg_root", {
			waiting_on: [asking],
			topics: {
				// The hub counts the pull request too; the panel counts the rows it shows.
				counts: { total: 4, done: 2, in_progress: 0, not_started: 0, stuck: 1, waiting: 1 },
				items: [
					{
						kind: "handoff",
						title: "Fix CI",
						bucket: "stuck",
						state: "failed",
						who: [],
						id: "hnd_1",
					},
					{ kind: "step", title: "Plan", bucket: "done", state: "done", who: [], id: "msg_root" },
					askTopic,
					{
						kind: "reference",
						title: "acme/web-app#12",
						bucket: "done",
						state: "merged",
						who: [],
						id: "msg_pr",
					},
				],
			},
		}),
	});
	const progress = panel(page).locator('[data-section="progress"]');
	await expect(progress.getByText("3 topics · 1 done · 1 stuck · 1 waiting")).toBeVisible();
	await expect(progress.getByText("acme/web-app#12")).toHaveCount(0);
	// The waiting ask is the first row.
	await expect(progress.getByRole("listitem").nth(0)).toContainText(
		"May I merge #12 now that CI is green?",
	);
	// Only the rows that name a message jump: an open point's or step's id is the thread's (#600).
	await expect(progress.getByRole("button", { name: "Show the message" })).toHaveCount(1);
	await progress.getByRole("button", { name: "Show the message" }).click();
	await expect(page).toHaveURL(/message=msg_reply/);
});

const longTitle =
	"Move the staging database to the new region, keep the old one read-only for a week and tell the on-call people";

/** Each Progress row's tag and title: the tag is one line high and sits above the title, never beside it (#689). */
async function expectTagsAboveTitles(rows: ReturnType<Page["locator"]>) {
	const boxes = await rows.evaluateAll((items) =>
		items.map((item) => {
			const tag = item.querySelector<HTMLElement>('[data-item="tag"]');
			const title = item.querySelector<HTMLElement>('[data-item="title"]');
			if (!tag || !title) return null;
			const style = getComputedStyle(tag);
			const line =
				Number.parseFloat(style.lineHeight) +
				Number.parseFloat(style.paddingTop) +
				Number.parseFloat(style.paddingBottom);
			const t = tag.getBoundingClientRect();
			return {
				label: tag.textContent,
				height: t.height,
				line,
				above: t.bottom <= title.getBoundingClientRect().top,
			};
		}),
	);
	expect(boxes.length).toBeGreaterThan(0);
	for (const box of boxes) {
		expect(box, "every row has a tag and a title").not.toBeNull();
		if (!box) continue;
		expect(box.height, `"${box.label}" is one line high`).toBeLessThanOrEqual(box.line + 1);
		expect(box.above, `"${box.label}" sits above its title`).toBe(true);
	}
}

const longRows = overviewOf("msg_root", {
	topics: {
		counts: { total: 3, done: 0, in_progress: 1, not_started: 1, stuck: 0, waiting: 1 },
		items: [
			{
				kind: "open_point",
				title: longTitle,
				bucket: "in_progress",
				state: "in_progress",
				who: [anna],
				id: "msg_root",
			},
			{
				kind: "step",
				title: `${longTitle}, then the next step`,
				bucket: "not_started",
				state: "not_started",
				who: [],
				id: "msg_root",
			},
			askTopic,
		],
	},
	waiting_on: [asking],
});

test("a Progress row puts its tag on its own line above a long title, and doesn't name its kind (#689)", async ({
	page,
}) => {
	await open(page, { current: longRows });
	const progress = panel(page).locator('[data-section="progress"]');
	await expect(progress.getByText(longTitle, { exact: true })).toBeVisible();
	await expectTagsAboveTitles(progress.locator("li[data-bucket]"));
	for (const kind of ["Open point", "Step", "Ask", "Handoff"]) {
		await expect(progress.getByText(kind, { exact: true })).toHaveCount(0);
	}
	await page.screenshot({ path: screenshotPath("689-progress-rows.png") });

	// The phone's sheet: the same rows, narrower.
	await page.setViewportSize({ width: 390, height: 844 });
	await page.getByRole("button", { name: "Show the Overview" }).click();
	const sheet = page.getByRole("dialog", { name: "Overview" });
	await expect(sheet.getByText(longTitle, { exact: true })).toBeVisible();
	await expectTagsAboveTitles(sheet.locator("li[data-bucket]"));
	await page.screenshot({ path: screenshotPath("689-progress-rows-sheet.png") });
});

test("the agents tag turns red when an agent failed, and its popover says so", async ({ page }) => {
	const overview = { current: overviewOf("msg_root") };
	const { stream } = await open(page, overview);
	const tag = panel(page).locator('[data-tag="agents"]');
	await expect(tag).toHaveAttribute("data-tone", "neutral");

	overview.current = overviewOf("msg_root", {
		agents: [
			{ agent: annasAgent, state: "failed", runner_offline: false, since: "2026-12-01T10:35:00Z" },
		],
	});
	stream.publish(activityChanged(1, "msg_root", annasAgent, "failed", "2026-12-01T10:35:00Z"));
	await expect(tag).toHaveAttribute("data-tone", "danger");
	await panel(page).getByRole("button", { name: "Agents: 1" }).click();
	await expect(page.getByRole("dialog").getByText("Anna's agent couldn't finish.")).toBeVisible();
});

/** Two sub-agents of a swarm Anna's agent leads from the thread (#612): count and state only. */
const subAgents = [
	{
		agent: annasAgent,
		swarm_id: "swm_1",
		number: 1,
		label: "Anna's agent › sub-agent 1",
		state: "running" as const,
		since: "2026-12-01T10:31:05Z",
	},
	{
		agent: annasAgent,
		swarm_id: "swm_1",
		number: 2,
		label: "Anna's agent › sub-agent 2",
		state: "requested" as const,
		since: "2026-12-01T10:32:00Z",
	},
];

test("the agents tag counts a lead between turns and its sub-agents, and lists them under it (#690)", async ({
	page,
}) => {
	const overview = {
		current: overviewOf("msg_root", { participants: [anna, annasAgent, bob] }),
	};
	const { stream } = await open(page, overview);
	const tag = panel(page).locator('[data-tag="agents"]');
	// The agent took part and is between turns: it counts, and nothing says it works.
	await expect(tag).toHaveText("Agents: 1");

	// It leads a swarm from the thread: its sub-agents at work count, the running one works.
	overview.current = overviewOf("msg_root", {
		participants: [anna, annasAgent, bob],
		sub_agents: [
			...subAgents,
			{
				agent: annasAgent,
				swarm_id: "swm_1",
				number: 3,
				label: "Anna's agent › sub-agent 3",
				state: "done",
				since: "2026-12-01T10:32:30Z",
			},
		],
	});
	stream.publish(activityChanged(1, "msg_root", annasAgent, "idle", "2026-12-01T10:33:00Z"));
	await expect(tag).toHaveText("Agents: 3 · 1 working");
	await panel(page).getByRole("button", { name: "Agents: 3 · 1 working" }).click();
	const popover = page.getByRole("dialog", { name: "Agents in this thread" });
	const lead = popover.locator("li").filter({ hasText: "Anna's agent · idle" });
	await expect(lead).toHaveAttribute("data-state", "idle");
	await expect(lead.locator("[data-sub-agent]")).toHaveText([
		"Anna's agent › sub-agent 1 · working",
		"Anna's agent › sub-agent 2 · waiting for a runner",
	]);
	await page.keyboard.press("Escape");

	// A turn starts: the lead is working, first, with its sub-agents still under it.
	overview.current = overviewOf("msg_root", {
		participants: [anna, annasAgent, bob],
		agents: [
			{ agent: annasAgent, state: "working", runner_offline: false, since: "2026-12-01T10:35:00Z" },
		],
		sub_agents: subAgents,
	});
	stream.publish(activityChanged(2, "msg_root", annasAgent, "working", "2026-12-01T10:35:00Z"));
	await expect(tag).toHaveText("Agents: 3 · 2 working");
	await panel(page).getByRole("button", { name: "Agents: 3 · 2 working" }).click();
	await expect(popover.locator(":scope > ul > li")).toHaveCount(1);
	await expect(popover.locator(":scope > ul > li").first()).toHaveAttribute(
		"data-state",
		"working",
	);
	await expect(popover.getByText("Anna's agent is working…")).toBeVisible();
	await expect(popover.locator("[data-sub-agent]")).toHaveCount(2);
});

for (const theme of themes) {
	test(`the agents popover of a lead with two sub-agents in ${theme} (#690)`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		const carasAgent = {
			type: "agent" as const,
			id: "agt_cara",
			handle: "cara/agent",
			display_name: "Cara's agent",
		};
		await open(page, {
			current: overviewOf("msg_root", {
				participants: [anna, annasAgent, bob, carasAgent],
				agents: [
					{
						agent: annasAgent,
						state: "working",
						runner_offline: false,
						since: "2026-12-01T10:35:00Z",
					},
				],
				sub_agents: subAgents,
			}),
		});
		await panel(page).getByRole("button", { name: "Agents: 4 · 2 working" }).click();
		const popover = page.getByRole("dialog", { name: "Agents in this thread" });
		await expect(popover.getByText("Cara's agent · idle")).toBeVisible();
		await animationsDone(page);
		await page.screenshot({ path: screenshotPath(`690-agents-popover-${theme}.png`) });
	});
}
