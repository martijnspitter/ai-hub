// Live pull request and issue state in the thread (#636, ADR-0037): the Overview's "Pull requests and issues" with
// state, title, author and reviewers; a link in a message as one reference tag with its state (#729); the hub's event
// lines ("GitHub · merged", then the item's tag), folded when there are many; and `thread.linked_item_changed` moving a
// state live.
// With no connection nothing is drawn that wasn't before.
import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	annasAgent,
	channel,
	hubEvent,
	message,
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

const dev = channel("dev", "Building the hub with the hub");
const hub = { type: "system", id: "sys_hub", handle: "hub", display_name: "Hub" } as const;
const prUrl = "https://github.com/acme/web-app/pull/812";

const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"Fix is up in https://github.com/acme/web-app/pull/812, see acme/api#7 too.",
	"2026-12-01T10:00:00Z",
);

type Reference = components["schemas"]["ThreadReference"];

/** A reference as the hub says it for a repo its connection covers; `title: undefined` leaves the title out. */
const reference = (
	over: Partial<Omit<Reference, "title">> & { title?: string | undefined } = {},
): Reference => {
	const { title, ...rest } = {
		kind: "pull_request",
		repo: "acme/web-app",
		number: 812,
		url: prUrl,
		label: "acme/web-app#812",
		title: "Fix the login redirect",
		state: "open",
		source: "webhook",
		author: "anna",
		reviewers: ["bob", "carol"],
		linked_by: "message",
		...over,
	} as Reference;
	return title === undefined ? rest : { ...rest, title };
};

const issue: Reference = {
	kind: "either",
	repo: "acme/api",
	number: 7,
	url: "https://github.com/acme/api/issues/7",
	label: "acme/api#7",
	state: "unknown",
};

/** The hub's event line for a pull request that changed (`external_event@1`), as a notice in the thread. */
function eventLine(id: string, at: string, change: string, state: string, over = {}) {
	const data = {
		source: "github",
		kind: "pull_request",
		repo: "acme/web-app",
		number: 812,
		change,
		state,
		title: "Fix the login redirect",
		url: prUrl,
		...over,
	};
	return {
		...message(id, "msg_root", hub, `GitHub · pull request acme/web-app#812 ${change}`, at),
		cards: [
			{
				type: "external_event",
				version: 1,
				data: data as never,
				text: `GitHub · pull request acme/web-app#812 ${change}`,
			},
		],
	};
}

type Overview = ReturnType<typeof overviewOf>;

async function open(page: Page, overview: Overview, messages = [root]) {
	const stream = await mockLiveEventStream(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	const last = messages.at(-1)?.created_at ?? root.created_at;
	const t = thread(root, messages.length - 1, last);
	await mockChannelThreads(page, dev, [t]);
	await mockThread(page, t, messages);
	const requests = await mockThreadOverview(page, "msg_root", () => overview);
	await page
		.context()
		.route("https://github.com/**", (route) =>
			route.fulfill({ contentType: "text/html", body: "<title>GitHub</title>" }),
		);
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/channels/dev/threads/msg_root");
	return { stream, requests };
}

const panel = (page: Page) => page.getByRole("complementary", { name: "Overview" });
const messages = (page: Page) => page.getByRole("list", { name: "Messages" });
const linkedChanged = (seq: number, over: Record<string, unknown> = {}) =>
	hubEvent(seq, "thread.linked_item_changed", "thread:msg_root", {
		thread_id: "msg_root",
		source: "github",
		repository: "acme/web-app",
		number: 812,
		kind: "pull_request",
		title: "Fix the login redirect",
		state: "merged",
		previous_state: "open",
		change: "merged",
		url: prUrl,
		author: "anna",
		reviewers: ["bob", "carol"],
		withheld: [],
		...over,
	});

test("the Overview lists each item with its state, title, author, reviewers and how it was linked", async ({
	page,
}) => {
	await open(page, overviewOf("msg_root", { references: [reference(), issue], live_events: true }));

	const rows = panel(page).getByTestId("reference-row");
	await expect(rows).toHaveCount(2);
	const pr = rows.filter({ hasText: "acme/web-app#812" });
	await expect(pr.getByText("Open", { exact: true })).toBeVisible();
	// The title is in the tag, once (#835); the row says what kind it is.
	await expect(pr.locator("[data-reference-title]")).toHaveText("Fix the login redirect");
	await expect(pr.getByText("Fix the login redirect", { exact: true })).toHaveCount(1);
	await expect(pr).toContainText("Pull request");
	await expect(pr).toContainText("Opened by anna · Review asked of bob, carol");
	await expect(pr).toContainText("Linked in a message");
	// The repo the connection doesn't cover stays as it was (its tag without a state, #729); and live events arrive, so
	// no note.
	const unknown = rows.filter({ hasText: "acme/api#7" });
	await expect(unknown.locator("[data-reference-tag]")).toBeVisible();
	await expect(unknown.locator("[data-reference-state]")).toHaveCount(0);
	await expect(panel(page).getByText("No live events")).toHaveCount(0);
});

test("a link in a message shows the item's state, a link whose state is unknown none", async ({
	page,
}) => {
	await open(page, overviewOf("msg_root", { references: [reference(), issue], live_events: true }));

	const body = messages(page).getByRole("article");
	await expect(body.getByRole("link", { name: "acme/web-app#812" })).toBeVisible();
	await expect(body.locator("[data-reference-state]")).toHaveCount(1);
	await expect(body.locator('[data-reference-state="acme/web-app#812"]')).toHaveText("Open");
});

test("the hub's event lines are drawn as compact entries from GitHub, never as a person's message", async ({
	page,
}) => {
	const merged = eventLine("msg_evt", "2026-12-01T10:30:00Z", "merged", "merged");
	await open(
		page,
		overviewOf("msg_root", { references: [reference({ state: "merged" })], live_events: true }),
		[root, merged],
	);

	const line = messages(page).getByRole("region", { name: "Event from GitHub" });
	await expect(line).toContainText("GitHub · merged");
	// The item is one reference tag (#729): its link, its state now.
	const tag = line.locator("[data-reference-tag]");
	await expect(tag).toHaveAttribute("data-reference-tag", "split");
	await expect(tag).toContainText("pull request on GitHub");
	await expect(tag.getByText("Merged", { exact: true })).toBeVisible();
	await expect(tag.getByRole("link", { name: "acme/web-app#812" })).toHaveAttribute("href", prUrl);
	await expect(tag.locator("[data-reference-title]")).toHaveText("Fix the login redirect");
	await expect(line.getByText("Fix the login redirect", { exact: true })).toHaveCount(1);
	// One message by a person, no entry with an author for the event.
	await expect(messages(page).getByRole("article")).toHaveCount(1);
});

test("a title withheld says so, in the event line and in the Overview", async ({ page }) => {
	const withheld = eventLine("msg_evt", "2026-12-01T10:30:00Z", "opened", "open", {
		title: undefined,
		title_withheld: true,
	});
	await open(
		page,
		overviewOf("msg_root", {
			references: [reference({ title: undefined, withheld: ["title"] })],
			live_events: true,
		}),
		[root, withheld],
	);

	await expect(
		messages(page)
			.getByRole("region", { name: "Event from GitHub" })
			.getByText("withheld: secret detected"),
	).toBeVisible();
	await expect(
		panel(page).getByTestId("reference-row").getByText("withheld: secret detected"),
	).toBeVisible();
});

test("`thread.linked_item_changed` moves the pill from open to merged, in the Overview and beside the link, without a new read", async ({
	page,
}) => {
	const { stream, requests } = await open(
		page,
		overviewOf("msg_root", { references: [reference(), issue], live_events: true }),
	);
	const pill = messages(page).locator('[data-reference-state="acme/web-app#812"]');
	const row = panel(page).getByTestId("reference-row").filter({ hasText: "acme/web-app#812" });
	await expect(pill).toHaveText("Open");
	const reads = requests.length;

	stream.publish(linkedChanged(1, { reviewers: ["bob"] }));

	await expect(pill).toHaveText("Merged");
	await expect(row.getByText("Merged", { exact: true })).toBeVisible();
	await expect(row).toContainText("Review asked of bob");
	await expect(row).not.toContainText("carol");
	expect(requests.length).toBe(reads);
});

test('"No live events" shows, quietly, when the connection gets no deliveries', async ({
	page,
}) => {
	await open(
		page,
		overviewOf("msg_root", { references: [reference({ source: "fetch" })], live_events: false }),
	);

	await expect(panel(page).getByText("No live events")).toBeVisible();
	await expect(
		panel(page).getByTestId("reference-row").getByText("Open", { exact: true }),
	).toBeVisible();
});

test("with no connection nothing changes: states from cards, unknown ones without a state, no tags in messages, no note", async ({
	page,
}) => {
	await open(
		page,
		overviewOf("msg_root", {
			references: [
				{ ...issue, state: "unknown" },
				{
					...issue,
					repo: "acme/web-app",
					number: 812,
					label: "acme/web-app#812",
					url: prUrl,
					kind: "pull_request",
					state: "merged",
					source: "card",
				},
			],
		}),
	);

	const rows = panel(page).getByTestId("reference-row");
	await expect(
		rows.filter({ hasText: "acme/api#7" }).locator("[data-reference-state]"),
	).toHaveCount(0);
	await expect(
		rows.filter({ hasText: "acme/web-app#812" }).getByText("Merged", { exact: true }),
	).toBeVisible();
	await expect(rows.filter({ hasText: "acme/web-app#812" })).not.toContainText("Opened by");
	await expect(panel(page).getByText("No live events")).toHaveCount(0);
});

test("a long run of event lines is folded into one line that opens them", async ({ page }) => {
	const changes = [
		["opened", "open"],
		["ready for review", "open"],
		["converted to draft", "draft"],
		["reopened", "open"],
		["merged", "merged"],
	] as const;
	const lines = changes.map(([change, state], i) =>
		eventLine(`msg_evt${i}`, `2026-12-01T10:${10 + i}:00Z`, change, state),
	);
	await open(
		page,
		overviewOf("msg_root", { references: [reference({ state: "merged" })], live_events: true }),
		[root, ...lines],
	);

	const fold = messages(page).getByTestId("event-run");
	await expect(fold.getByText("5 events from GitHub")).toBeVisible();
	await expect(messages(page).getByRole("region", { name: "Event from GitHub" })).toHaveCount(0);
	await fold.getByText("5 events from GitHub").click();
	await expect(messages(page).getByRole("region", { name: "Event from GitHub" })).toHaveCount(5);
	await expect(fold).toContainText("GitHub · converted to draft");
	await expect(fold.locator('[data-reference-tag-state="Draft"]')).toHaveCount(1);
});

const themes = ["light", "dark", "high-contrast"] as const;
for (const theme of themes) {
	for (const size of [
		{ name: "wide", width: 1440, height: 900, panel: false },
		{ name: "390", width: 390, height: 844, panel: true },
	]) {
		test(`live state in ${theme}, ${size.name}`, async ({ page }) => {
			await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
			const lines = [
				eventLine("msg_e1", "2026-12-01T10:10:00Z", "opened", "open"),
				eventLine("msg_e2", "2026-12-01T10:20:00Z", "merged", "merged"),
			];
			await open(
				page,
				overviewOf("msg_root", {
					references: [
						reference({ state: "merged" }),
						issue,
						reference({
							number: 9,
							label: "acme/web-app#9",
							url: "https://github.com/acme/web-app/pull/9",
							title: undefined,
							withheld: ["title"],
							state: "draft",
							reviewers: [],
						}),
					],
					live_events: false,
				}),
				[root, ...lines],
			);
			await page.setViewportSize({ width: size.width, height: size.height });
			await expect(messages(page).getByRole("region", { name: "Event from GitHub" })).toHaveCount(
				2,
			);
			await expect(messages(page).locator("[data-reference-state]")).toHaveCount(1);
			await page.screenshot({ path: screenshotPath(`linked-items-${size.name}-${theme}.png`) });
			if (size.panel) {
				await page.goto("/channels/dev/threads/msg_root?panel=overview");
			}
			await expect(page.getByText("No live events")).toBeVisible();
			await page.screenshot({
				path: screenshotPath(`linked-items-${size.name}-${theme}-panel.png`),
			});
		});
	}
}
