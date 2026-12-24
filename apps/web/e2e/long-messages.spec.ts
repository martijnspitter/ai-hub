// A very long message folds behind Show more (#886): its start is shown, the rest opens by the button or by whatever brings
// it into view (the keyboard's focus, the browser's find), and what you were reading stays where it was on screen.
import { expect, type Locator, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockEventStream,
	mockPost,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";
import { inEachTheme } from "./themes";

const dev = channel("dev");
const paragraphs = Array.from(
	{ length: 60 },
	(_, i) => `Finding ${i + 1}. The retry queue keeps its order when a runner goes away.`,
);
const report = [
	"## Report",
	...paragraphs,
	"The last line, with [the numbers](https://docs.example.test/numbers).",
].join("\n\n");
const root = message("msg_root", "msg_root", anna, "How did it go?", "2026-12-01T10:00:00Z");
const long = message("msg_long", "msg_root", annasAgent, report, "2026-12-01T10:05:00Z");
const short = message("msg_short", "msg_root", anna, "Thanks!", "2026-12-01T10:10:00Z");
const longRoot = message("msg_report", "msg_report", annasAgent, report, "2026-12-01T10:20:00Z");
const theThread = thread(root, 2, short.created_at);
const reportThread = thread(longRoot, 0, longRoot.created_at);

const replies = (page: Page) => page.getByRole("region", { name: "Thread" });
const theReport = (page: Page) =>
	replies(page).getByRole("article").filter({ hasText: "Finding 1." });
const more = (within: Locator) => within.getByRole("button", { name: "Show more" });
const less = (within: Locator) => within.getByRole("button", { name: "Show less" });
const top = async (locator: Locator) => (await locator.boundingBox())?.y ?? Number.NaN;
const height = async (locator: Locator) => (await locator.boundingBox())?.height ?? Number.NaN;

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [theThread, reportThread]);
	await mockThread(page, theThread, [root, long, short]);
	await mockThread(page, reportThread, [longRoot]);
});

test("a long message shows its start; Show more opens it in place and Show less brings its start back", async ({
	page,
}) => {
	await page.goto("/channels/dev/threads/msg_root");
	const article = theReport(page);
	await expect(more(article)).toHaveAttribute("aria-expanded", "false");
	expect(await height(article)).toBeLessThan(800);
	// The short ones have no button, and the reply after the report is on screen.
	await expect(replies(page).getByRole("button", { name: "Show more" })).toHaveCount(1);
	await expect(replies(page).getByText("Thanks!")).toBeInViewport();
	await inEachTheme(page, (theme) =>
		page.screenshot({ path: screenshotPath(`886-long-message-${theme}.png`) }),
	);

	// The thread was at its end, which it follows: opening the message doesn't carry you to the new end.
	const before = await top(article);
	await more(article).click();
	await expect(less(article)).toHaveAttribute("aria-expanded", "true");
	await expect.poll(() => height(article)).toBeGreaterThan(1200);
	await expect.poll(async () => Math.abs((await top(article)) - before)).toBeLessThan(2);

	await less(article).click();
	await expect(more(article)).toBeVisible();
	await expect(article.getByText(paragraphs[0] ?? "", { exact: true })).toBeInViewport();
});

test("focus on something in the hidden part opens the message", async ({ page }) => {
	await page.goto("/channels/dev/threads/msg_root");
	const article = theReport(page);
	await expect(more(article)).toBeVisible();

	const link = article.getByRole("link", { name: "the numbers" });
	await link.focus();
	await expect(less(article)).toBeVisible();
	await expect(link).toBeInViewport();
});

test("a message that grows tall because you opened its code stays open", async ({ page }) => {
	const code = Array.from({ length: 80 }, (_, i) => `line ${i + 1}`).join("\n");
	const log = message(
		"msg_long",
		"msg_root",
		annasAgent,
		`The log:\n\n\`\`\`\n${code}\n\`\`\``,
		long.created_at,
	);
	await mockThread(page, theThread, [root, log, short]);
	await page.goto("/channels/dev/threads/msg_root");
	const article = replies(page).getByRole("article").filter({ hasText: "The log:" });
	await expect(more(article)).toHaveCount(0);
	await article.getByRole("button", { name: "Show 56 more lines" }).click();
	await expect(less(article)).toBeVisible();
	expect(await height(article)).toBeGreaterThan(1200);
});

test("a link to a long message opens the thread at its start", async ({ page }) => {
	await page.goto("/channels/dev/threads/msg_root?message=msg_long");
	const article = theReport(page);
	await expect(more(article)).toBeVisible();
	await expect(article.getByRole("heading", { name: "Report" })).toBeInViewport();
});

test("in a channel a long first message folds; Show more keeps your place and doesn't open the thread", async ({
	page,
}) => {
	await page.goto("/channels/dev");
	const article = page.getByRole("article").filter({ hasText: "Finding 1." });
	await expect(more(article)).toBeVisible();
	const before = await top(article);
	await more(article).click();
	await expect(less(article)).toBeVisible();
	await expect.poll(async () => Math.abs((await top(article)) - before)).toBeLessThan(2);
	await expect(page).toHaveURL(/\/channels\/dev$/);
});

test("a long message you send is folded while it is on its way", async ({ page }) => {
	await mockPost(page, "/v1/threads/msg_root/replies", ({ body }) =>
		message("msg_new", "msg_root", anna, body, "2026-12-01T10:30:00Z"),
	);
	await page.goto("/channels/dev/threads/msg_root");
	await page.getByRole("combobox", { name: "Reply in thread" }).fill(`Mine.\n\n${report}`);
	await page.getByRole("button", { name: "Send", exact: true }).click();
	const mine = replies(page).getByRole("article").filter({ hasText: "Mine." });
	await expect(more(mine)).toBeVisible();
	expect(await height(mine)).toBeLessThan(800);
});

test.describe("on a phone", () => {
	test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true });

	test("Show more is a 44px target and the page doesn't get wider", async ({ page }) => {
		await page.goto("/channels/dev/threads/msg_root");
		const article = theReport(page);
		expect(await height(more(article))).toBeGreaterThanOrEqual(44);
		await more(article).tap();
		await expect(less(article)).toBeVisible();
		expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390);
	});
});
