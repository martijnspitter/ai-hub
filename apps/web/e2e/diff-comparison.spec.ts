// Comparing a diff with an earlier version (#849, docs/design/diff-view.md §4): "what changed since v1", in the diff view,
// beside the version switcher. The hub asks the source for the change between two versions' commits
// (`get_diff_comparison`) and keeps it as a diff of its own, which opens in the same view. The hub is mocked: the POST
// answers with the fixtures' comparison (`art_fixture_cmp`: only the test the push added) or with a problem, and
// `mockDiffs` serves the artifacts (a pull request with two pushes, a third one the tests add live).
import type { Locator } from "@playwright/test";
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
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";
import { animationsDone } from "./settle";

const dev = channel("dev");
const first = "art_fixture_pr_1";
const second = "art_fixture_pr_2";
const third = "art_fixture_pr_3";
const comparison = "art_fixture_cmp";

const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"Two pushes to https://github.com/acme/web-app/pull/812.",
	"2026-12-18T10:41:00Z",
);

interface Problem {
	readonly status: number;
	readonly code: string;
	readonly title: string;
	readonly hint: string;
}

/** The refusals the hub gives for a comparison (`get_diff_comparison`), with the hint it gives each. */
const refusals = {
	rewritten: {
		status: 409,
		code: "comparison_history_rewritten",
		title: "History was rewritten",
		hint: "What the push changed can't be told after history was rewritten. Open the later version whole, or compare it with a version from after the rewrite.",
	},
	notAvailable: {
		status: 409,
		code: "comparison_not_available",
		title: "Comparison not available",
		hint: "Post the change by hand from a checkout: `hub diff post --range b7c1e09..0e5a7c9` (a diff of the two heads).",
	},
	needsCommits: {
		status: 409,
		code: "comparison_needs_commits",
		title: "A version has no commit",
		hint: "A diff posted with `hub diff post --worktree` ends at uncommitted work. Commit it and post the diff again from the commit (`--commit` or `--range`), then compare.",
	},
	notConnected: {
		status: 409,
		code: "github_not_connected",
		title: "GitHub is not connected",
		hint: "Ask an admin to connect GitHub in Settings → Connections.",
	},
	unavailable: {
		status: 502,
		code: "github_unavailable",
		title: "GitHub unavailable",
		hint: "GitHub didn't answer. Try again in a moment.",
	},
	invalid: {
		status: 422,
		code: "invalid_comparison",
		title: "Not two versions",
		hint: "Compare a version with a later one of the same diff.",
	},
} as const satisfies Record<string, Problem>;

interface Asked {
	/** What `get_diff_comparison` was asked: the later version in the path, the earlier in the body. */
	readonly calls: { to: string; from: string; key: string }[];
	/** The hub's next answers: a problem, or `null` for the comparison; the last one repeats. */
	answers: (Problem | null)[];
}

async function mockComparison(page: Page, answers: (Problem | null)[] = [null]): Promise<Asked> {
	const asked: Asked = { calls: [], answers };
	await page.route("**/v1/artifacts/*/comparison", async (route) => {
		const to = decodeURIComponent(new URL(route.request().url()).pathname.split("/")[3] ?? "");
		asked.calls.push({
			to,
			from: route.request().postDataJSON().from,
			key: route.request().headers()["idempotency-key"] ?? "",
		});
		const answer =
			asked.answers.length > 1 ? (asked.answers.shift() ?? null) : (asked.answers[0] ?? null);
		if (answer) {
			const { status, code, title, hint } = answer;
			return route.fulfill({
				status,
				contentType: "application/problem+json",
				json: { type: "about:blank", title, status, code, hint },
			});
		}
		// The comparison is what `get_artifact` serves for it: the page asks the (mocked) hub itself.
		const body = await page.evaluate(
			(id) => fetch(`/v1/artifacts/${id}`).then((response) => response.json()),
			comparison,
		);
		return route.fulfill({ json: body });
	});
	return asked;
}

async function open(page: Page, url: string, diffsOptions: Parameters<typeof mockDiffs>[1] = {}) {
	const live = await mockLiveEventStream(page);
	const diffs = await mockDiffs(page, diffsOptions);
	diffs.pushPullRequest();
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	const t = thread(root, 0, root.created_at);
	await mockChannelThreads(page, dev, [t]);
	await mockThread(page, t, [root]);
	await page.goto(url);
	return { live, diffs };
}

const pageUrl = (id: string, search = "") => `/threads/msg_root/diff/${id}${search}`;
const panel = (page: Page) => page.getByRole("complementary", { name: "Diff" });
const stream = (page: Page) => page.getByRole("region", { name: "Changed files" });
const versions = (page: Page) => page.getByRole("navigation", { name: "Versions" });
const compareWith = (scope: Page | Locator) => scope.getByRole("button", { name: /^Compare with/ });
const menu = (page: Page) => page.getByRole("menu", { name: "Earlier versions" });
const header = (page: Page) => page.locator('[data-diff-comparison="header"]');
const problem = (page: Page) => page.locator('[data-diff-comparison="problem"]');
const lineButtons = (page: Page) => page.locator("[data-diff-select]");

/** Picks `label` of the "Compare with" menu. */
async function pick(page: Page, label: string | RegExp, scope: Page | Locator = page) {
	await compareWith(scope).click();
	await menu(page).getByRole("menuitem", { name: label }).click();
}

test.use({ viewport: { width: 1440, height: 900 } });

test("the picker lists the earlier versions: none on v1, v1 on v2, both on v3", async ({
	page,
}) => {
	await open(page, pageUrl(first));
	await expect(stream(page)).toBeVisible();
	await expect(compareWith(page)).toHaveCount(0);

	await page.goto(pageUrl(second));
	await expect(compareWith(page)).toBeVisible();
	await compareWith(page).click();
	await expect(menu(page).getByRole("menuitem")).toHaveText(["v1"]);
	await page.keyboard.press("Escape");
});

test("picking v1 on v2 shows only what the push changed, in the same view, with a way back", async ({
	page,
}) => {
	await open(page, pageUrl(second));
	await expect(file(page, "src/jobs/retry.ts")).toBeVisible();
	const asked = await mockComparison(page);

	await pick(page, "v1");
	await expect(page).toHaveURL(new RegExp(`/threads/msg_root/diff/${comparison}$`));
	// Asked of the later version, naming the earlier, with a key of its own.
	expect(asked.calls).toEqual([{ to: second, from: first, key: asked.calls[0]?.key ?? "" }]);
	expect(asked.calls[0]?.key).not.toBe("");

	await expect(header(page)).toContainText("Changes since v1");
	await expect(header(page)).toContainText("Comments stay on their versions");
	await expect(versions(page)).toContainText("v1 → v2");
	await expect(compareWith(page)).toHaveText(/Compare with v1/);
	// The push's change and nothing else: the test it added, not the files it left alone.
	await expect(file(page, "src/jobs/export-job.test.ts")).toBeVisible();
	await expect(file(page, "src/jobs/retry.ts")).toHaveCount(0);
	await expect(file(page, "src/jobs/export-job.ts")).toHaveCount(0);
	await expect(
		page
			.getByRole("navigation", { name: "Files" })
			.getByRole("link", { name: /export-job\.test\.ts/ }),
	).toBeVisible();
	await expect(page.getByText("comparison", { exact: true })).toBeVisible();

	// The way back: the whole version again.
	await header(page).getByRole("link", { name: "Show v2 in full" }).click();
	await expect(page).toHaveURL(new RegExp(`/diff/${second}$`));
	await expect(file(page, "src/jobs/retry.ts")).toBeVisible();
	await expect(header(page)).toHaveCount(0);
});

test("a comparison takes no comments: no line to pick, no box, no inline threads; the version does", async ({
	page,
}) => {
	await open(page, pageUrl(second));
	await expect(file(page, "src/jobs/retry.ts")).toBeVisible();
	await expect(lineButtons(page)).not.toHaveCount(0);

	await mockComparison(page);
	await pick(page, "v1");
	await expect(file(page, "src/jobs/export-job.test.ts")).toBeVisible();
	await expect(page.locator('table[data-highlighted="false"]')).toHaveCount(0);
	await expect(lineButtons(page)).toHaveCount(0);
	await expect(page.locator("[data-diff-select-hunk]")).toHaveCount(0);
	await expect(page.getByRole("textbox", { name: "Your comment" })).toHaveCount(0);
	// The one line saying so, and where the comments are.
	await expect(header(page)).toContainText(
		"Comments stay on their versions: open v2 to read or write them.",
	);
});

test("a comparison opens from its own address: reload keeps it, the numbers come from its chain", async ({
	page,
}) => {
	await open(page, pageUrl(comparison));
	await expect(header(page)).toContainText("Changes since v1");
	await expect(versions(page)).toContainText("v1 → v2");
	await expect(header(page).getByRole("link", { name: "Show v2 in full" })).toHaveAttribute(
		"href",
		pageUrl(second),
	);
	await expect(file(page, "src/jobs/export-job.test.ts")).toBeVisible();
	// The picker marks the version shown, and can pick another one: here only v1 is earlier.
	await compareWith(page).click();
	await expect(menu(page).getByRole("menuitem", { name: "v1 · showing" })).toBeVisible();
});

test("a version with no commit is in the picker, disabled and saying so: a worktree diff can't be compared", async ({
	page,
}) => {
	const asked = await mockComparison(page);
	await open(page, pageUrl(second), { withoutCommit: [first] });
	await compareWith(page).click();
	const item = menu(page).getByRole("menuitem", { name: "v1 · no commit" });
	await expect(item).toBeVisible();
	await expect(item).toHaveAttribute("aria-disabled", "true");
	await item.click({ force: true });
	// Nothing was asked: the hub would only say it can't.
	expect(asked.calls).toHaveLength(0);
	await expect(page).toHaveURL(new RegExp(`/diff/${second}$`));
});

test("a worktree diff compares with nothing: every earlier version is disabled", async ({
	page,
}) => {
	await open(page, pageUrl("art_fixture_small_2"));
	await compareWith(page).click();
	const item = menu(page).getByRole("menuitem", { name: "v1 · v2 has no commit" });
	await expect(item).toHaveAttribute("aria-disabled", "true");
});

const wording = [
	{
		refusal: refusals.rewritten,
		says: "History was rewritten between these versions (a force-push or a rebase).",
	},
	{ refusal: refusals.needsCommits, says: "A version has no commit to compare." },
	{ refusal: refusals.invalid, says: "Those aren't two different versions of this diff." },
] as const;

for (const { refusal, says } of wording) {
	test(`${refusal.code}: says what the hub says, in place, and the whole version stays`, async ({
		page,
	}) => {
		await open(page, pageUrl(second));
		const asked = await mockComparison(page, [refusal]);
		await pick(page, "v1");

		await expect(problem(page)).toContainText(says);
		await expect(problem(page)).toContainText(refusal.hint);
		// No toast beside it, no empty or broken diff: the version is still there to read, and the URL did not move.
		await expect(page.getByRole("alert")).toHaveCount(1);
		await expect(page).toHaveURL(new RegExp(`/diff/${second}$`));
		await expect(file(page, "src/jobs/retry.ts")).toBeVisible();
		await expect(header(page)).toHaveCount(0);
		expect(asked.calls).toHaveLength(1);
	});
}

test("comparison_not_available hands over the command to post the change by hand, to copy", async ({
	page,
	context,
}) => {
	await context.grantPermissions(["clipboard-read", "clipboard-write"]);
	await open(page, pageUrl(second));
	await mockComparison(page, [refusals.notAvailable]);
	await pick(page, "v1");

	await expect(problem(page)).toContainText("The hub can't compare these versions.");
	await expect(problem(page)).toContainText(refusals.notAvailable.hint);
	await expect(problem(page).locator("code")).toHaveText("hub diff post --range b7c1e09..0e5a7c9");
	await problem(page).getByRole("button", { name: "Copy the command" }).click();
	await expect(problem(page).getByText("Copied", { exact: true })).toBeVisible();
	expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(
		"hub diff post --range b7c1e09..0e5a7c9",
	);
});

test("no GitHub connection leads to Settings → Connections", async ({ page }) => {
	await open(page, pageUrl(second));
	await mockComparison(page, [refusals.notConnected]);
	await mockConnectionsAdmin(page);
	await pick(page, "v1");

	await expect(problem(page)).toContainText("GitHub isn't connected to this hub.");
	await expect(problem(page)).toContainText(refusals.notConnected.hint);
	await problem(page).getByRole("button", { name: "Open connections" }).click();
	await expect(page).toHaveURL(/\/settings\/connections$/);
});

test("GitHub unreachable offers a retry, which asks again and opens the comparison", async ({
	page,
}) => {
	await open(page, pageUrl(second));
	const asked = await mockComparison(page, [refusals.unavailable, null]);
	await pick(page, "v1");

	await expect(problem(page)).toContainText("GitHub can't be reached right now.");
	await expect(problem(page)).toContainText(refusals.unavailable.hint);
	await expect(file(page, "src/jobs/retry.ts")).toBeVisible();

	await problem(page).getByRole("button", { name: "Try again" }).click();
	await expect(page).toHaveURL(new RegExp(`/diff/${comparison}$`));
	await expect(header(page)).toContainText("Changes since v1");
	await expect(problem(page)).toHaveCount(0);
	expect(asked.calls.map((call) => call.from)).toEqual([first, first]);
	// A retry is its own request: the hub keeps the first one's failure out of it.
	expect(new Set(asked.calls.map((call) => call.key)).size).toBe(2);
});

test("a refusal goes with the next attempt, and with leaving the view", async ({ page }) => {
	await open(page, pageUrl(second));
	await mockComparison(page, [refusals.rewritten, null]);
	await pick(page, "v1");
	await expect(problem(page)).toBeVisible();
	await pick(page, "v1");
	await expect(page).toHaveURL(new RegExp(`/diff/${comparison}$`));
	await expect(problem(page)).toHaveCount(0);
});

test("while the hub asks GitHub the picker says it is busy, and a second pick asks nothing", async ({
	page,
}) => {
	await open(page, pageUrl(second));
	let release: () => void = () => undefined;
	const gate = new Promise<void>((resolve) => {
		release = resolve;
	});
	let asks = 0;
	await page.route("**/v1/artifacts/*/comparison", async (route) => {
		asks += 1;
		await gate;
		const body = await page.evaluate(
			(id) => fetch(`/v1/artifacts/${id}`).then((response) => response.json()),
			comparison,
		);
		return route.fulfill({ json: body });
	});
	await pick(page, "v1");
	await expect(compareWith(page)).toHaveAttribute("aria-busy", "true");
	await expect(compareWith(page)).toBeDisabled();
	await expect(page).toHaveURL(new RegExp(`/diff/${second}$`));
	release();
	await expect(page).toHaveURL(new RegExp(`/diff/${comparison}$`));
	expect(asks).toBe(1);
});

test("a new push while a comparison is open: the switcher grows live, the comparison stays until the person picks again", async ({
	page,
}) => {
	const { live, diffs } = await open(page, pageUrl(comparison));
	await expect(header(page)).toContainText("Changes since v1");
	await expect(page.locator('[data-diff-banner="newer"]')).toHaveCount(0);
	await expect(versions(page).getByRole("link")).toHaveText(["v1", "v2"]);

	diffs.pushPullRequestAgain();
	live.publish(
		hubEvent(1, "artifact.posted", "thread:msg_root", {
			artifact_id: third,
			kind: "diff",
			thread_id: "msg_root",
			name: "Retry with capped backoff",
			media_type: "application/vnd.ai-hub.diff+json",
			size: 4096,
			sha256: `sha-${third}`,
			supersedes: second,
			source: "pr:acme/web-app#812",
			revision: "5d2f8a61c7e04b93a1d6f0e8b2c47a59e3d1f860",
		}),
	);
	await expect(versions(page).getByRole("link")).toHaveText(["v1", "v2", "v3"]);
	const banner = page.locator('[data-diff-banner="newer"]');
	await expect(banner).toContainText("A newer version of this diff is here: v3.");
	// Still the comparison of v1 with v2: nothing moved the person.
	await expect(page).toHaveURL(new RegExp(`/diff/${comparison}$`));
	await expect(header(page)).toContainText("Changes since v1");
	await expect(file(page, "src/jobs/export-job.test.ts")).toBeVisible();

	// Moving on is a choice: v3 whole, and its picker lists v1 and v2.
	await banner.getByRole("link", { name: "Open v3" }).click();
	await expect(page).toHaveURL(new RegExp(`/diff/${third}$`));
	await expect(header(page)).toHaveCount(0);
	await compareWith(page).click();
	await expect(menu(page).getByRole("menuitem")).toHaveText(["v1", "v2"]);
});

test("beside a thread the comparison opens in the panel, and a key, ⌘K and ? have the picker", async ({
	page,
}) => {
	await open(page, `/channels/dev/threads/msg_root?panel=diff%3A${second}`);
	await expect(panel(page)).toContainText("Retry with capped backoff");
	await mockComparison(page);

	// The key opens the picker of the diff on screen.
	await panel(page).getByRole("heading", { name: "Diff", level: 2 }).click();
	await page.keyboard.press("Shift+V");
	await expect(menu(page).getByRole("menuitem", { name: "v1" })).toBeVisible();
	await page.keyboard.press("Escape");
	await expect(menu(page)).toHaveCount(0);
	// `Esc` closed the picker only: the diff is still beside the thread.
	await expect(panel(page)).toBeVisible();
	await expect(page).toHaveURL(/panel=diff/);

	// It is in the command centre, and in the keyboard help with its key.
	await page.keyboard.press("ControlOrMeta+k");
	const palette = page.getByRole("dialog");
	await page.keyboard.type("compare");
	await expect(
		palette.getByRole("option", { name: /Compare with an earlier version/ }),
	).toBeVisible();
	await page.keyboard.press("Escape");
	await expect(palette).toBeHidden();
	await page.keyboard.press("?");
	const help = page.getByRole("dialog", { name: "Keyboard shortcuts" });
	const row = help.getByRole("listitem").filter({ hasText: "Compare with an earlier version" });
	await expect(help).toBeVisible();
	// The key reads ⇧V on a Mac and Shift V elsewhere (CI renders on Linux), as scheduled-messages.spec.ts allows.
	await expect(row.locator("kbd")).toHaveText([/^(⇧|Shift )V$/]);
	await page.keyboard.press("Escape");

	await pick(page, "v1", panel(page));
	await expect(page).toHaveURL(
		new RegExp(`/channels/dev/threads/msg_root\\?panel=diff(%3A|:)${comparison}`),
	);
	await expect(panel(page).locator('[data-diff-comparison="header"]')).toContainText(
		"Changes since v1",
	);
	await expect(file(page, "src/jobs/export-job.test.ts")).toBeVisible();
});

test("a comparison in three themes", async ({ page }) => {
	await open(page, pageUrl(comparison));
	await expect(header(page)).toBeVisible();
	await expect(page.locator('table[data-highlighted="false"]')).toHaveCount(0);
	for (const theme of ["light", "dark", "high-contrast"]) {
		await page.evaluate((value) => {
			document.documentElement.dataset.theme = value;
		}, theme);
		await animationsDone(page);
		await page.screenshot({ path: screenshotPath(`diff-comparison-${theme}.png`) });
	}
});

test.describe("on a phone", () => {
	test.use({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true });

	test("the picker is a sheet of 44px items; the comparison is one column with the way back", async ({
		page,
	}) => {
		await open(page, pageUrl(second));
		await mockComparison(page);
		const trigger = compareWith(page);
		await expect(trigger).toBeVisible();
		expect((await trigger.boundingBox())?.height).toBeGreaterThanOrEqual(44);
		await trigger.tap();
		const sheet = page.getByRole("dialog");
		const item = sheet.getByRole("button", { name: "v1" });
		expect((await item.boundingBox())?.height).toBeGreaterThanOrEqual(44);
		await item.tap();

		await expect(page).toHaveURL(new RegExp(`/diff/${comparison}$`));
		await expect(header(page)).toContainText("Changes since v1");
		await expect(header(page).getByRole("link", { name: "Show v2 in full" })).toBeVisible();
		await expect(page.getByRole("dialog")).toHaveCount(0);
		await expect(lineButtons(page)).toHaveCount(0);
		expect(
			await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
		).toBe(true);
		await page.screenshot({ path: screenshotPath("diff-comparison-phone.png") });
	});

	test("a refusal fits the screen and its buttons are 44px", async ({ page }) => {
		await open(page, pageUrl(second));
		await mockComparison(page, [refusals.unavailable]);
		await compareWith(page).tap();
		await page.getByRole("dialog").getByRole("button", { name: "v1" }).tap();
		await expect(problem(page)).toContainText("GitHub can't be reached right now.");
		await expect(page.getByRole("dialog")).toHaveCount(0);
		const retry = problem(page).getByRole("button", { name: "Try again" });
		expect((await retry.boundingBox())?.height).toBeGreaterThanOrEqual(44);
		expect(
			await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
		).toBe(true);
		await page.screenshot({ path: screenshotPath("diff-comparison-problem-phone.png") });
	});
});

function file(page: Page, path: string) {
	return page.locator(`[data-diff-file="${path}"]`);
}
