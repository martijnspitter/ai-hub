// "View diff" on a pull request's tag (#445, docs/design/diff-view.md §3 source B): the hub reads the pull request from
// its GitHub connection (`get_pull_request_diff`) and the diff opens in the diff view. The hub is mocked: the POST answers
// with the fixtures' pull request (`art_fixture_pr_*`, what a fetched diff looks like: a file withheld by the secret
// guard, a large file with its link on GitHub, files not listed, posted by the hub) and `mockDiffs` serves the artifact.
import type { components } from "../src/shared/api/schema.gen";
import { mockDiffs } from "./diffs-mocks";
import { expect, type Page, test } from "./fixtures";
import {
	annasAgent,
	channel,
	hubEvent,
	message,
	mockChannels,
	mockChannelThreads,
	mockConnectionsAdmin,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	mockThreadOverview,
	overviewOf,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type Reference = components["schemas"]["ThreadReference"];

const dev = channel("dev", "Building the hub with the hub");
const prUrl = "https://github.com/acme/web-app/pull/812";
const first = "art_fixture_pr_1";

const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"Fix is up in https://github.com/acme/web-app/pull/812, see acme/api#7 too.",
	"2026-12-01T10:00:00Z",
);

const pullRequest: Reference = {
	kind: "pull_request",
	repo: "acme/web-app",
	number: 812,
	url: prUrl,
	label: "acme/web-app#812",
	title: "Fix the login redirect",
	state: "open",
	source: "webhook",
	author: "anna",
	reviewers: ["bob"],
	linked_by: "message",
};
const issue: Reference = {
	kind: "either",
	repo: "acme/api",
	number: 7,
	url: "https://github.com/acme/api/issues/7",
	label: "acme/api#7",
	state: "open",
	source: "webhook",
};

interface Asked {
	readonly links: string[];
	readonly keys: string[];
}

/** Answers `get_pull_request_diff` with the pull request's diff, or with a problem; `gate` holds the answer back. */
async function mockPullRequestDiff(
	page: Page,
	answer: { problem?: { status: number; code: string; title: string; hint: string } } = {},
	gate?: Promise<void>,
): Promise<Asked> {
	const asked: Asked = { links: [], keys: [] };
	await page.route("**/v1/threads/msg_root/pull-request-diff", async (route) => {
		asked.links.push(route.request().postDataJSON().link);
		asked.keys.push(route.request().headers()["idempotency-key"] ?? "");
		await gate;
		if (answer.problem) {
			const { status, code, title, hint } = answer.problem;
			return route.fulfill({
				status,
				contentType: "application/problem+json",
				json: { type: "about:blank", title, status, code, hint },
			});
		}
		// The artifact and its chain are what `get_artifact` serves for it: the page asks the (mocked) hub itself.
		const body = await page.evaluate(
			(id) => fetch(`/v1/artifacts/${id}`).then((response) => response.json()),
			first,
		);
		return route.fulfill({ json: body });
	});
	return asked;
}

async function open(page: Page, url = "/channels/dev/threads/msg_root") {
	const live = await mockLiveEventStream(page);
	const diffs = await mockDiffs(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	const t = thread(root, 0, root.created_at);
	await mockChannelThreads(page, dev, [t]);
	await mockThread(page, t, [root]);
	await mockThreadOverview(page, "msg_root", () =>
		overviewOf("msg_root", { references: [pullRequest, issue], live_events: true }),
	);
	await page.goto(url);
	return { live, diffs };
}

const messages = (page: Page) => page.getByRole("list", { name: "Messages" });
const messageTag = (page: Page) =>
	messages(page).locator('[data-reference-tag="split"]').filter({ hasText: "web-app#812" });
const viewDiff = (tag: ReturnType<typeof messageTag>) =>
	tag.getByRole("button", { name: "View diff" });
const panel = (page: Page) => page.getByRole("complementary", { name: "Diff" });
const stream = (page: Page) => page.getByRole("region", { name: "Changed files" });

test.use({ viewport: { width: 1440, height: 900 } });

test("a pull request's tag ends in View diff; an issue's tag has none", async ({ page }) => {
	await mockPullRequestDiff(page);
	await open(page);
	await expect(messageTag(page)).toBeVisible();
	await expect(viewDiff(messageTag(page))).toBeVisible();
	await expect(viewDiff(messageTag(page))).toHaveAttribute("title", "View diff");
	const issueTag = messages(page).locator('[data-reference-tag="rail"]');
	await expect(issueTag).toBeVisible();
	await expect(issueTag.getByRole("button", { name: "View diff" })).toHaveCount(0);

	// The Overview's Links list has it on the same tag.
	const overview = page.getByRole("complementary", { name: "Overview" });
	await expect(
		overview.locator('[data-reference-tag="split"]').getByRole("button", { name: "View diff" }),
	).toBeVisible();
});

test("View diff opens the pull request's diff in the panel, and the second open asks the hub again for the stored one", async ({
	page,
}) => {
	const asked = await mockPullRequestDiff(page);
	await open(page);

	await viewDiff(messageTag(page)).click();
	await expect(page).toHaveURL(
		/\/channels\/dev\/threads\/msg_root\?panel=diff(%3A|:)art_fixture_pr_1/,
	);
	await expect(panel(page).getByRole("heading", { name: "Diff", level: 2 })).toBeVisible();
	await expect(panel(page)).toContainText("Retry with capped backoff");
	await expect(asked.links).toEqual(["acme/web-app#812"]);

	// Closing the panel and opening again: the hub returns the diff it stored, and it is the same one.
	await page.getByRole("link", { name: "Close the diff" }).click();
	await expect(panel(page)).toHaveCount(0);
	await viewDiff(messageTag(page)).click();
	await expect(page).toHaveURL(/panel=diff(%3A|:)art_fixture_pr_1/);
	await expect(asked.links).toEqual(["acme/web-app#812", "acme/web-app#812"]);
	// Each open is its own request to the hub (the hub is what remembers), with its own key.
	expect(new Set(asked.keys).size).toBe(2);
});

test("while the hub reads the pull request the button says it is busy and a second click asks nothing", async ({
	page,
}) => {
	let release: () => void = () => undefined;
	const gate = new Promise<void>((resolve) => {
		release = resolve;
	});
	const asked = await mockPullRequestDiff(page, {}, gate);
	await open(page);

	const button = viewDiff(messageTag(page));
	await button.click();
	await expect(button).toHaveAttribute("aria-busy", "true");
	await button.click({ force: true });
	await expect.poll(() => asked.links.length).toBe(1);
	// Nothing opened yet.
	await expect(page).not.toHaveURL(/panel=diff/);

	release();
	await expect(page).toHaveURL(/panel=diff(%3A|:)art_fixture_pr_1/);
	await expect(asked.links).toHaveLength(1);
	await expect(button).toHaveAttribute("aria-busy", "false");
});

const refusals = [
	{
		name: "no GitHub connection",
		status: 409,
		code: "github_not_connected",
		title: "GitHub is not connected",
		hint: "Ask an admin to connect GitHub in Settings → Connections.",
		says: "GitHub isn't connected to this hub.",
	},
	{
		name: "a pull request the thread doesn't reference",
		status: 422,
		code: "pull_request_not_in_thread",
		title: "Not in this thread",
		hint: "Only a pull request this thread references can be opened.",
		says: "This thread doesn't reference that pull request.",
	},
	{
		name: "a pull request GitHub doesn't show",
		status: 404,
		code: "github_item_not_found",
		title: "Not found",
		hint: "Check the link, and that the GitHub App can see the repo.",
		says: "GitHub doesn't show that pull request or commit to this hub.",
	},
	{
		name: "GitHub unreachable",
		status: 502,
		code: "github_unavailable",
		title: "GitHub unavailable",
		hint: "GitHub didn't answer. Try again in a moment.",
		says: "GitHub can't be reached right now. Try again in a moment.",
	},
] as const;

for (const refusal of refusals) {
	test(`${refusal.name}: the notice says it and shows the hub's hint, and nothing opens`, async ({
		page,
	}) => {
		await mockPullRequestDiff(page, { problem: refusal });
		await open(page);
		const button = viewDiff(messageTag(page));
		await button.click();
		const notice = page.getByRole("alert");
		await expect(notice).toContainText(refusal.says);
		await expect(notice).toContainText(refusal.hint);
		await expect(page).not.toHaveURL(/panel=diff/);
		// The button is ready again: a retry is one click.
		await expect(button).toHaveAttribute("aria-busy", "false");
	});
}

test("no GitHub connection leads to Settings → Connections", async ({ page }) => {
	await mockPullRequestDiff(page, { problem: refusals[0] });
	await mockConnectionsAdmin(page);
	await open(page);
	await viewDiff(messageTag(page)).click();
	await page.getByRole("alert").getByRole("button", { name: "Open connections" }).click();
	await expect(page).toHaveURL(/\/settings\/connections$/);
});

test("⌘K while a pull request's tag has focus offers View diff for it", async ({ page }) => {
	const asked = await mockPullRequestDiff(page);
	await open(page);

	await viewDiff(messageTag(page)).focus();
	await page.keyboard.press("ControlOrMeta+k");
	const palette = page.getByRole("dialog");
	await page.keyboard.type("pull request");
	await palette.getByRole("option", { name: /View the diff of this pull request/ }).click();
	await expect.poll(() => asked.links).toEqual(["acme/web-app#812"]);
	await expect(page).toHaveURL(/panel=diff(%3A|:)art_fixture_pr_1/);
});

test("⌘K with no pull request tag under the pointer or focus doesn't offer it", async ({
	page,
}) => {
	await mockPullRequestDiff(page);
	await open(page);
	await expect(messageTag(page)).toBeVisible();
	await page.keyboard.press("ControlOrMeta+k");
	await page.keyboard.type("pull request");
	await expect(
		page.getByRole("dialog").getByRole("option", { name: /View the diff of this pull request/ }),
	).toHaveCount(0);
});

test.describe("a diff fetched from GitHub", () => {
	test("a withheld file shows its path and counts and no rows, a large one links to GitHub, the files not listed are said and linked, and the hub is the author", async ({
		page,
	}) => {
		await open(page, `/threads/msg_root/diff/${first}`);
		const header = page.locator("header").filter({ hasText: "Retry with capped backoff" });
		await expect(header).toContainText("acme/web-app#812");
		await expect(header).toContainText("pull request");
		await expect(header).toContainText("Posted by Hub");

		const withheld = page.locator('[data-diff-file="config/prod.ts"]');
		await expect(withheld).toContainText("+4");
		await expect(withheld).toContainText("−1");
		await expect(withheld.locator("[data-diff-note]")).toHaveText(
			"Withheld: a secret was detected",
		);
		await expect(withheld.locator("table")).toHaveCount(0);
		await expect(withheld.getByRole("link")).toHaveCount(0);

		const large = page.locator('[data-diff-file="data/export.json"]');
		await expect(large.locator("[data-diff-note]")).toHaveText("Large file · 4812 lines not shown");
		const onGithub = large.getByRole("link", { name: "View on GitHub" });
		await expect(onGithub).toHaveAttribute(
			"href",
			"https://github.com/acme/web-app/pull/812/files#diff-3f9a1c",
		);
		await expect(onGithub).toHaveAttribute("target", "_blank");
		await expect(onGithub).toHaveAttribute("rel", "noopener noreferrer");

		const omitted = page.locator('[data-diff-banner="omitted"]');
		await expect(omitted).toContainText("20 more files are not listed here.");
		const more = omitted.getByRole("link", { name: "See them on GitHub" });
		await expect(more).toHaveAttribute("href", "https://github.com/acme/web-app/pull/812/files");
		await expect(more).toHaveAttribute("rel", "noopener noreferrer");
		await page.screenshot({ path: screenshotPath("pull-request-diff-page.png") });
	});

	test("a push adds a version while the diff is open: it is offered, with no reload", async ({
		page,
	}) => {
		const { live, diffs } = await open(page, `/threads/msg_root/diff/${first}`);
		await expect(stream(page)).toBeVisible();
		await expect(page.locator('[data-diff-banner="newer"]')).toHaveCount(0);
		// One version: a badge, not yet a chain to move along.
		await expect(page.getByRole("navigation", { name: "Versions" })).toHaveCount(0);

		diffs.pushPullRequest();
		live.publish(
			hubEvent(1, "artifact.posted", "thread:msg_root", {
				artifact_id: "art_fixture_pr_2",
				kind: "diff",
				thread_id: "msg_root",
				name: "Retry with capped backoff",
				media_type: "application/vnd.ai-hub.diff+json",
				size: 4096,
				sha256: "sha-art_fixture_pr_2",
				supersedes: first,
				source: "pr:acme/web-app#812",
				revision: "0e5a7c93d1b8f2460a9e3c7d5b1f48a6c20d9e71",
			}),
		);
		const banner = page.locator('[data-diff-banner="newer"]');
		await expect(banner).toContainText("A newer version of this diff is here: v2.");
		await expect(page.getByRole("navigation", { name: "Versions" })).toContainText("v1 of 2");
		// The person moves when they choose: the page stayed on v1 until the link is followed.
		await expect(page).toHaveURL(new RegExp(`/diff/${first}$`));
		await banner.getByRole("link", { name: "Open v2" }).click();
		await expect(page).toHaveURL(/\/diff\/art_fixture_pr_2$/);
		await expect(page.getByRole("navigation", { name: "Versions" })).toContainText("v2 of 2");
		await expect(page.locator('[data-diff-banner="newer"]')).toHaveCount(0);
	});
});

test.describe("on a phone", () => {
	test.use({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true });

	test("View diff is a 44px target and opens the diff on its own page", async ({ page }) => {
		await mockPullRequestDiff(page);
		await open(page);
		const button = viewDiff(messageTag(page));
		await expect(button).toBeVisible();
		const box = await button.boundingBox();
		expect(box?.width).toBeGreaterThanOrEqual(44);
		expect(box?.height).toBeGreaterThanOrEqual(44);
		// The target doesn't make the tag taller: it stays on its line.
		expect((await messageTag(page).boundingBox())?.height).toBeLessThanOrEqual(24);

		await button.tap();
		await expect(page).toHaveURL(/\/threads\/msg_root\/diff\/art_fixture_pr_1$/);
		await expect(page.locator("[data-diff-page]")).toBeVisible();
		await expect(page.locator('[data-diff-banner="omitted"]')).toBeVisible();
		expect(
			await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
		).toBe(true);
		await page.screenshot({ path: screenshotPath("pull-request-diff-phone.png") });
	});
});
