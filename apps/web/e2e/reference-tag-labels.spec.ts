// Short reference tag labels (#754) and an issue's status in its tag (#761). A tag reads as its provider's mark and
// `web-app#812`, `#826` or `ENG-1235`; the full name is its tooltip and its link's accessible name. At the Overview's
// width the number is never cut: a long repo name is cut first. An issue's status shows in the provider's word, its look
// from its kind (`state_type`), and moves live with `thread.linked_item_changed`.
import type { components } from "../src/shared/api/schema.gen";
import { expect, type Locator, type Page, test } from "./fixtures";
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

const dev = channel("dev", "Building the hub with the hub");
const longRepo = "acme/web-app-with-a-long-name-for-the-overview";
const prUrl = `https://github.com/${longRepo}/pull/812`;
const issueUrl = "https://github.com/acme/web-app/issues/826";
const linearUrl = "https://linear.app/acme/issue/ENG-1235";

const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	`Fix is up in ${prUrl}, for ${issueUrl}.`,
	"2026-12-01T10:00:00Z",
);

// `state_type` comes with #763's spec; until it is generated the mocks add it to the generated shape.
type Reference = components["schemas"]["ThreadReference"] & { state_type?: string };

const pull: Reference = {
	kind: "pull_request",
	repo: longRepo,
	number: 812,
	url: prUrl,
	label: `${longRepo}#812`,
	title: "Fix the login redirect",
	state: "open",
	source: "webhook",
	provider: "github",
	linked_by: "message",
	ci: { state: "failed", done: 5, total: 5, failed: 2 },
};

const issue: Reference = {
	kind: "issue",
	repo: "acme/web-app",
	number: 826,
	url: issueUrl,
	label: "acme/web-app#826",
	title: "Login redirect loops",
	state: "open",
	source: "webhook",
	provider: "github",
	status: "In progress",
	state_type: "started",
	linked_by: "message",
};

const linear: Reference = {
	kind: "issue",
	repo: "ENG",
	number: 1235,
	url: linearUrl,
	label: "ENG-1235",
	title: "Roll out the login fix",
	state: "closed",
	source: "webhook",
	provider: "linear",
	status: "Done",
	state_type: "completed",
	linked_by: "link",
};

async function open(page: Page) {
	const stream = await mockLiveEventStream(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	const t = thread(root, 0, root.created_at);
	await mockChannelThreads(page, dev, [t]);
	await mockThread(page, t, [root]);
	await mockThreadOverview(page, "msg_root", () =>
		overviewOf("msg_root", { references: [pull, issue, linear], live_events: true }),
	);
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/channels/dev/threads/msg_root");
	return stream;
}

const panel = (page: Page) => page.getByRole("complementary", { name: "Overview" });
const rowOf = (page: Page, name: string) =>
	panel(page)
		.getByTestId("reference-row")
		.filter({ has: page.getByRole("link", { name, exact: true }) });

/** What a part of the tag shows against what it holds: cut when it shows less. */
const widths = (part: Locator) =>
	part.evaluate((el) => ({ shown: el.clientWidth, whole: el.scrollWidth }));

test("the Overview's tags show their mark and short label, the number in full at the side panel's width (#754)", async ({
	page,
}) => {
	await open(page);
	const side = await panel(page).boundingBox();
	for (const [name, provider, short] of [
		[`${longRepo}#812, pull request on GitHub`, "github", "#812"],
		["acme/web-app#826, issue on GitHub", "github", "#826"],
		["ENG-1235, issue on Linear", "linear", "ENG-1235"],
	] as const) {
		const tag = rowOf(page, name).locator("[data-reference-tag]");
		await expect(tag).toHaveCount(1);
		await expect(tag.locator(`[data-reference-provider="${provider}"]`)).toBeVisible();
		await expect(tag.locator("[data-reference-label]")).toHaveAttribute("title", name);
		const number = tag.locator("[data-reference-number]");
		await expect(number).toHaveText(short);
		const { shown, whole } = await widths(number);
		expect(shown).toBe(whole);
		// The whole tag stays inside the side panel, on one line.
		const box = await tag.boundingBox();
		expect(box && side && box.x + box.width <= side.x + side.width).toBe(true);
		expect(box?.height).toBeLessThanOrEqual(24);
	}
	// The long repo is what gives way: cut, without the owner.
	const repo = rowOf(page, `${longRepo}#812, pull request on GitHub`).locator(
		"[data-reference-repo]",
	);
	await expect(repo).toHaveText("web-app-with-a-long-name-for-the-overview");
	const { shown, whole } = await widths(repo);
	expect(shown).toBeLessThan(whole);
	// An issue's label is its number alone, a Linear issue's its key.
	await expect(
		rowOf(page, "acme/web-app#826, issue on GitHub").locator("[data-reference-repo]"),
	).toHaveCount(0);
	// In a message the same tag reads the same.
	const messages = page.getByRole("list", { name: "Messages" });
	await expect(
		messages.getByRole("link", { name: "acme/web-app#826, issue on GitHub", exact: true }),
	).toContainText("#826");
});

test("an issue's tag shows its status in the provider's word with its kind's look, and moves live (#761)", async ({
	page,
}) => {
	const stream = await open(page);
	const issueTag = rowOf(page, "acme/web-app#826, issue on GitHub").locator("[data-reference-tag]");
	await expect(issueTag).toHaveAttribute("data-reference-tag-state", "In progress");
	await expect(issueTag).toHaveClass(/border-l-accent/);
	const linearTag = rowOf(page, "ENG-1235, issue on Linear").locator("[data-reference-tag]");
	await expect(linearTag).toHaveAttribute("data-reference-tag-state", "Done");
	await expect(linearTag).toHaveClass(/border-l-success/);

	const moved = {
		thread_id: "msg_root",
		source: "github",
		repository: "acme/web-app",
		number: 826,
		kind: "issue",
		title: "Login redirect loops",
		state: "closed",
		previous_state: "open",
		change: "closed",
		url: issueUrl,
		author: "anna",
		reviewers: [],
		withheld: [],
		status: "Not planned",
		state_type: "not_planned",
	};
	stream.publish(hubEvent(1, "thread.linked_item_changed", "thread:msg_root", moved));

	await expect(issueTag).toHaveAttribute("data-reference-tag-state", "Not planned");
	await expect(issueTag).toHaveClass(/border-l-ink-muted/);
});
