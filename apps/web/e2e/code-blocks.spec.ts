// Code in messages looks and behaves like code (#161): highlighted (Shiki, loaded lazily), a header with the language
// and a copy button, long blocks folded, diffs coloured per line, inline code styled; diagrams still draw.
import { expect, type Page, test } from "./fixtures";
import {
	annasAgent,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockEventStream,
	mockServerInfo,
	mockSession,
	thread,
} from "./hub-mocks";

const dev = channel("dev");
const fence = (language: string, ...lines: string[]) =>
	["```" + language, ...lines, "```"].join("\n");

const go = fence("go", "func main() {", '\tfmt.Println("hi")', "}");
const ts = fence("ts", "const answer: number = 42;");
const unknown = fence("klingon", "Qapla'");
const long = fence(
	"ts",
	...Array.from({ length: 60 }, (_, i) => `export const line${i + 1} = ${i + 1};`),
);
const diff = fence("diff", "--- a/main.go", "+++ b/main.go", "-old()", "+new()", " same()");
const diagram = fence("mermaid", "flowchart LR", "    List --> Thread");

const chat = (page: Page) => page.getByRole("list", { name: "Messages" }).first();
const block = (page: Page, nth: number) => chat(page).locator("[data-code-block]").nth(nth);

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await mockChannels(page, [dev]);
});

async function showMessage(page: Page, body: string) {
	const root = message("msg_1", "msg_1", annasAgent, body, "2026-12-01T10:00:00Z");
	await mockChannelThreads(page, dev, [thread(root, 0, root.created_at)]);
	await page.goto("/channels/dev");
}

test("go, ts and an unknown language render as code blocks with a label and a copy button", async ({
	page,
	context,
}) => {
	await context.grantPermissions(["clipboard-read", "clipboard-write"]);
	await showMessage(
		page,
		["Three blocks:", go, ts, unknown, "Run `make check` first."].join("\n\n"),
	);

	await expect(block(page, 0)).toHaveAttribute("data-code-block", "go");
	await expect(block(page, 0)).toHaveAttribute("data-highlighted", "true");
	await expect(block(page, 0)).toContainText("go");
	await expect(
		block(page, 0).locator("code span[style*='--color-code-token']").first(),
	).toBeVisible();
	await expect(block(page, 1)).toHaveAttribute("data-code-block", "typescript");
	await expect(block(page, 1)).toHaveAttribute("data-highlighted", "true");
	await expect(block(page, 1)).toContainText("ts");
	// A language we don't highlight keeps its label and shows plain text.
	await expect(block(page, 2)).toHaveAttribute("data-code-block", "text");
	await expect(block(page, 2)).toContainText("klingon");
	await expect(block(page, 2)).toHaveAttribute("data-highlighted", "false");
	await expect(block(page, 2).locator("pre")).toHaveText("Qapla'");

	await block(page, 0).getByRole("button", { name: "Copy" }).click();
	await expect(block(page, 0).getByRole("button", { name: "Copied" })).toBeVisible();
	expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(
		'func main() {\n\tfmt.Println("hi")\n}',
	);
	await expect(block(page, 0).getByRole("button", { name: "Copy" })).toBeVisible({ timeout: 4000 });

	const inline = chat(page).locator("p code");
	await expect(inline).toHaveText("make check");
	await expect(inline).toHaveCSS("font-family", /monospace|Menlo|SF Mono/);
});

test("an unlabelled fence is text, and highlighting doesn't move a line", async ({ page }) => {
	await showMessage(page, [fence("", "make check && make e2e"), go].join("\n\n"));

	await expect(block(page, 0)).toHaveAttribute("data-code-block", "text");
	await expect(block(page, 0)).toContainText("text");
	await expect(block(page, 0).locator("pre")).toHaveText("make check && make e2e");

	// Same lines, same boxes: the highlighted block is as tall as its plain lines were.
	const lines = block(page, 1).locator("code > span");
	await expect(lines).toHaveCount(3);
	await expect(block(page, 1)).toHaveAttribute("data-highlighted", "true");
	const heights = await lines.evaluateAll((spans) =>
		spans.map((span) => span.getBoundingClientRect().height),
	);
	expect(new Set(heights).size).toBe(1);
});

test("a 60-line block folds after 24 lines and scrolls sideways instead of wrapping", async ({
	page,
}) => {
	await showMessage(page, [long, fence("ts", `const wide = "${"x".repeat(400)}";`)].join("\n\n"));

	await expect(block(page, 0).locator("code > span")).toHaveCount(24);
	await block(page, 0).getByRole("button", { name: "Show 36 more lines" }).click();
	await expect(block(page, 0).locator("code > span")).toHaveCount(60);
	await expect(block(page, 0).getByRole("button", { name: /more lines/ })).toHaveCount(0);

	// The block's scroll area scrolls sideways (#754: its scroll bar hidden, a fade at the edge with more).
	const pane = block(page, 1).locator("[data-scroll-viewport]");
	await expect(pane.locator("code > span")).toHaveCount(1);
	const { scroll, client } = await pane.evaluate((element) => ({
		scroll: element.scrollWidth,
		client: element.clientWidth,
	}));
	expect(scroll).toBeGreaterThan(client);
});

test("a diff colours its added and removed lines; mermaid still draws", async ({ page }) => {
	await showMessage(page, [diff, diagram].join("\n\n"));

	const lines = block(page, 0).locator("code > span");
	await expect(lines.nth(2)).toHaveAttribute("data-diff", "removed");
	await expect(lines.nth(3)).toHaveAttribute("data-diff", "added");
	await expect(lines.nth(0)).not.toHaveAttribute("data-diff", /.+/);
	await expect(lines.nth(4)).not.toHaveAttribute("data-diff", /.+/);

	const drawn = chat(page).locator('[data-visualization="mermaid"]');
	await expect(drawn).toHaveAttribute("data-state", "drawn");
	await expect(drawn.locator("svg")).toContainText("Thread");
});

test("Shiki loads only for messages with code it highlights", async ({ page }) => {
	const chunks: string[] = [];
	page.on("request", (request) => {
		if (/(code-highlighter|shiki|engine-javascript)/.test(request.url())) {
			chunks.push(request.url());
		}
	});
	await showMessage(page, ["No code here, only `inline`.", unknown].join("\n\n"));
	await expect(block(page, 0)).toContainText("Qapla'");
	expect(chunks).toEqual([]);
});
