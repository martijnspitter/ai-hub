// A commit link in a thread (#850, docs/design/diff-view.md §3 source B): a message's commit URL is a commit tag
// (`acme/web-app@4e1c9d2`, its first line once the hub knows it, no state and no CI), and "View diff" on it opens the
// diff through `get_commit_diff`, as for a pull request (#445). A commit has one version: no version switcher and no
// "Compare with". The hub is mocked: the POST answers with the fixtures' commit (`art_fixture_commit_1`).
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
const commitUrl = "https://github.com/acme/web-app/commit/4e1c9d2";
const full = "4e1c9d2a7b8f0123456789abcdef0123456789ab";
const diffId = "art_fixture_commit_1";
const subject = "Retry with capped backoff";

const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	`The retry fix is in ${commitUrl}, and the review is on acme/api#7.`,
	"2026-12-01T10:00:00Z",
);

/** The commit as the hub lists it before anyone opened its diff: the sha as written, no title. */
const unopened: Reference = {
	kind: "commit",
	repo: "acme/web-app",
	number: 0,
	url: commitUrl,
	label: "acme/web-app@4e1c9d2",
	state: "unknown",
	linked_by: "message",
	sha: "4e1c9d2",
};
/** And after: the full sha, the first line and the stored diff. */
const opened: Reference = { ...unopened, sha: full, title: subject, diff_artifact_id: diffId };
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

/** Answers `get_commit_diff` with the commit's diff, or with a problem. */
async function mockCommitDiff(
	page: Page,
	answer: { problem?: { status: number; code: string; title: string; hint: string } } = {},
): Promise<Asked> {
	const asked: Asked = { links: [], keys: [] };
	await page.route("**/v1/threads/msg_root/commit-diff", async (route) => {
		asked.links.push(route.request().postDataJSON().link);
		asked.keys.push(route.request().headers()["idempotency-key"] ?? "");
		if (answer.problem) {
			const { status, code, title, hint } = answer.problem;
			return route.fulfill({
				status,
				contentType: "application/problem+json",
				json: { type: "about:blank", title, status, code, hint },
			});
		}
		const body = await page.evaluate(
			(id) => fetch(`/v1/artifacts/${id}`).then((response) => response.json()),
			diffId,
		);
		return route.fulfill({ json: body });
	});
	return asked;
}

async function open(
	page: Page,
	references: () => Reference[],
	url = "/channels/dev/threads/msg_root",
) {
	const live = await mockLiveEventStream(page);
	const diffs = await mockDiffs(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	const t = thread(root, 0, root.created_at);
	await mockChannelThreads(page, dev, [t]);
	await mockThread(page, t, [root]);
	const reads = await mockThreadOverview(page, "msg_root", () =>
		overviewOf("msg_root", { references: references(), live_events: true }),
	);
	await page.goto(url);
	return { live, diffs, reads };
}

const messages = (page: Page) => page.getByRole("list", { name: "Messages" });
const messageTag = (page: Page) =>
	messages(page).locator('[data-reference-tag="split"]').filter({ hasText: "web-app@4e1c9d2" });
const viewDiff = (tag: ReturnType<typeof messageTag>) =>
	tag.getByRole("button", { name: "View diff" });
const panel = (page: Page) => page.getByRole("complementary", { name: "Diff" });

test.use({ viewport: { width: 1440, height: 900 } });

test("a commit link is a tag: the repo and short sha, its first line once known, no state and no CI", async ({
	page,
}) => {
	await open(page, () => [opened, issue]);
	const tag = messageTag(page);
	await expect(tag).toBeVisible();
	await expect(tag.locator("[data-reference-title]")).toHaveText(subject);
	// The tag's link has the whole name: the commit, its first line and where it lives.
	await expect(
		tag.getByRole("link", {
			name: /acme\/web-app@4e1c9d2 Retry with capped backoff, commit on GitHub/,
		}),
	).toHaveAttribute("href", commitUrl);
	await expect(tag.locator("[data-reference-state], [data-reference-tag-ci]")).toHaveCount(0);

	// The Overview's Links has the same tag, with its kind.
	const overview = page.getByRole("complementary", { name: "Overview" });
	const row = overview.getByTestId("reference-row").filter({ hasText: "web-app@4e1c9d2" });
	await expect(row.locator("[data-reference-title]")).toHaveText(subject);
	await expect(row).toContainText("Commit");
	await expect(viewDiff(row.locator('[data-reference-tag="split"]'))).toBeVisible();
	await page.screenshot({ path: screenshotPath("commit-tag.png") });
});

test("before anyone opened its diff the tag has the short sha alone, and the hub's longer sha still finds it", async ({
	page,
}) => {
	await open(page, () => [unopened]);
	const tag = messageTag(page);
	await expect(tag).toBeVisible();
	await expect(tag.locator("[data-reference-title]")).toHaveCount(0);
	await expect(viewDiff(tag)).toBeVisible();

	// The hub holds the full sha once opened, the message wrote the short one: the same commit, so the same tag.
	await page.unroute("**/v1/threads/msg_root/overview");
	await mockThreadOverview(page, "msg_root", () =>
		overviewOf("msg_root", { references: [opened] }),
	);
	await page.reload();
	await expect(messageTag(page).locator("[data-reference-title]")).toHaveText(subject);
});

test("View diff opens the commit's diff in the panel: one version, nothing to compare", async ({
	page,
}) => {
	const asked = await mockCommitDiff(page);
	await open(page, () => [unopened]);

	await viewDiff(messageTag(page)).click();
	await expect(page).toHaveURL(
		/\/channels\/dev\/threads\/msg_root\?panel=diff(%3A|:)art_fixture_commit_1/,
	);
	await expect(panel(page).getByRole("heading", { name: "Diff", level: 2 })).toBeVisible();
	await expect(panel(page)).toContainText(subject);
	// What it asked: the tag's link (the commit as the message wrote it), with its own idempotency key.
	await expect(asked.links).toEqual(["acme/web-app@4e1c9d2"]);
	expect(asked.keys[0]).not.toBe("");

	// A commit never changes: no chain to move along and no comparison with an earlier version.
	await expect(page.getByRole("navigation", { name: "Versions" })).toHaveCount(0);
	await expect(panel(page).getByRole("button", { name: /Compare/ })).toHaveCount(0);
	await expect(panel(page).getByRole("link", { name: /Compare/ })).toHaveCount(0);
});

test("the hub's answer brings the title: the tag shows the commit's first line once the diff was stored", async ({
	page,
}) => {
	await mockCommitDiff(page);
	let stored = false;
	const { live, reads } = await open(page, () => [stored ? opened : unopened]);
	await expect(messageTag(page).locator("[data-reference-title]")).toHaveCount(0);

	await viewDiff(messageTag(page)).click();
	await expect(page).toHaveURL(/panel=diff(%3A|:)art_fixture_commit_1/);
	const before = reads.length;
	stored = true;
	live.publish(
		hubEvent(1, "artifact.posted", "thread:msg_root", {
			artifact_id: diffId,
			kind: "diff",
			thread_id: "msg_root",
			name: subject,
			media_type: "application/vnd.ai-hub.diff+json",
			size: 4096,
			sha256: `sha-${diffId}`,
			source: `commit:acme/web-app@${full}`,
			revision: full,
		}),
	);
	await expect.poll(() => reads.length).toBeGreaterThan(before);
	await expect(messageTag(page).locator("[data-reference-title]")).toHaveText(subject);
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
		name: "a commit the thread doesn't reference",
		status: 422,
		code: "commit_not_in_thread",
		title: "Not in this thread",
		hint: "Only a commit this thread links can be opened.",
		says: "This thread doesn't reference that commit.",
	},
	{
		name: "a commit GitHub doesn't show",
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
		await mockCommitDiff(page, { problem: refusal });
		await open(page, () => [unopened]);
		const button = viewDiff(messageTag(page));
		await button.click();
		const notice = page.getByRole("alert");
		await expect(notice).toContainText(refusal.says);
		await expect(notice).toContainText(refusal.hint);
		await expect(page).not.toHaveURL(/panel=diff/);
		await expect(button).toHaveAttribute("aria-busy", "false");
	});
}

test("no GitHub connection leads to Settings → Connections", async ({ page }) => {
	await mockCommitDiff(page, { problem: refusals[0] });
	await mockConnectionsAdmin(page);
	await open(page, () => [unopened]);
	await viewDiff(messageTag(page)).click();
	await page.getByRole("alert").getByRole("button", { name: "Open connections" }).click();
	await expect(page).toHaveURL(/\/settings\/connections$/);
});

test("⌘K while a commit's tag has focus offers View diff for it, and not the pull request's", async ({
	page,
}) => {
	const asked = await mockCommitDiff(page);
	await open(page, () => [unopened]);

	await viewDiff(messageTag(page)).focus();
	await page.keyboard.press("ControlOrMeta+k");
	await page.keyboard.type("diff of this");
	const palette = page.getByRole("dialog");
	await expect(
		palette.getByRole("option", { name: /View the diff of this pull request/ }),
	).toHaveCount(0);
	await palette.getByRole("option", { name: /View the diff of this commit/ }).click();
	await expect.poll(() => asked.links).toEqual(["acme/web-app@4e1c9d2"]);
	await expect(page).toHaveURL(/panel=diff(%3A|:)art_fixture_commit_1/);
});

test("⌘K with no commit tag under the pointer or focus doesn't offer it", async ({ page }) => {
	await mockCommitDiff(page);
	await open(page, () => [unopened]);
	await expect(messageTag(page)).toBeVisible();
	await page.keyboard.press("ControlOrMeta+k");
	await page.keyboard.type("diff of this");
	await expect(
		page.getByRole("dialog").getByRole("option", { name: /View the diff of this commit/ }),
	).toHaveCount(0);
});

test.describe("a commit's diff", () => {
	test("is its own page, from the hub, with no version badge chain", async ({ page }) => {
		await open(page, () => [opened], `/threads/msg_root/diff/${diffId}`);
		const header = page.locator("header").filter({ hasText: subject });
		await expect(header).toContainText("commit");
		await expect(header).toContainText("Posted by Hub");
		await expect(page.getByRole("navigation", { name: "Versions" })).toHaveCount(0);
		await expect(page.locator('[data-diff-file="config/prod.ts"] [data-diff-note]')).toHaveText(
			"Withheld: a secret was detected",
		);
		await page.screenshot({ path: screenshotPath("commit-diff-page.png") });
	});
});

test.describe("on a phone", () => {
	test.use({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true });

	test("View diff is a 44px target and opens the diff on its own page", async ({ page }) => {
		await mockCommitDiff(page);
		await open(page, () => [opened]);
		const button = viewDiff(messageTag(page));
		await expect(button).toBeVisible();
		const box = await button.boundingBox();
		expect(box?.width).toBeGreaterThanOrEqual(44);
		expect(box?.height).toBeGreaterThanOrEqual(44);
		// The target doesn't make the tag taller: it stays on its line.
		expect((await messageTag(page).boundingBox())?.height).toBeLessThanOrEqual(24);

		await button.tap();
		await expect(page).toHaveURL(/\/threads\/msg_root\/diff\/art_fixture_commit_1$/);
		await expect(page.locator("[data-diff-page]")).toBeVisible();
		expect(
			await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
		).toBe(true);
		await page.screenshot({ path: screenshotPath("commit-diff-phone.png") });
	});
});
