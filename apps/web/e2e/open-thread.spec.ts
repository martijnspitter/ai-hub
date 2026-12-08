// A thread opens by clicking its row in a timeline (#552): anywhere on the row, except on what does its own thing
// (a link, a button) and except while selecting text; ⌘-click and a middle click open a new tab; j/k + enter still open.
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	channel,
	directConversation,
	message,
	mockChannels,
	mockChannelThreads,
	mockConversations,
	mockConversationThreads,
	mockEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";

const dev = channel("dev");
const body = [
	"Starting on the agent CLI today, see [the docs](https://docs.example.test/cli).",
	"",
	"```go",
	"func main() {}",
	"```",
].join("\n");
const root = message("msg_root", "msg_root", annasAgent, body, "2026-12-01T10:05:00Z");
const other = message("msg_other", "msg_other", bob, "A second thread.", "2026-12-01T10:15:00Z");
const rootThread = thread(root, 1, "2026-12-01T10:10:00Z");
const otherThread = thread(other, 0, other.created_at);

const timeline = (page: Page) => page.getByRole("list", { name: "Messages" });
const row = (page: Page) => timeline(page).getByRole("listitem").filter({ hasText: "agent CLI" });
const thePanel = (page: Page) => page.getByRole("region", { name: "Thread" });

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [rootThread, otherThread]);
	await mockThread(page, rootThread, [root]);
	await mockThread(page, otherThread, [other]);
	await page.route("https://docs.example.test/**", (route) =>
		route.fulfill({ contentType: "text/html", body: "<title>docs</title>" }),
	);
});

test("a click on the message body opens the thread and selects the row", async ({ page }) => {
	await page.goto("/channels/dev");
	await row(page).getByText("Starting on the agent CLI").click();

	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_root/);
	await expect(thePanel(page)).toBeVisible();
});

test("a click on a link or the code copy button does only its own thing", async ({
	page,
	context,
}) => {
	await context.grantPermissions(["clipboard-read", "clipboard-write"]);
	await page.goto("/channels/dev");
	const link = row(page).getByRole("link", { name: "the docs" });
	await expect(link).toBeVisible();
	const popup = page.waitForEvent("popup");
	await link.click();
	await (await popup).close();
	await expect(page).toHaveURL(/\/channels\/dev$/);

	await row(page).getByRole("button", { name: "Copy" }).click();
	await expect(page).toHaveURL(/\/channels\/dev$/);
	await expect(page.getByRole("heading", { level: 1, name: "#dev" })).toBeVisible();
	await expect(thePanel(page)).toHaveCount(0);
});

test("selecting text by drag, or by a double click, doesn't open the thread", async ({ page }) => {
	await page.goto("/channels/dev");
	const text = row(page).getByText("Starting on the agent CLI");
	await text.dblclick();
	await expect
		.poll(() => page.evaluate(() => window.getSelection()?.toString() ?? ""))
		.not.toBe("");
	await expect(page).toHaveURL(/\/channels\/dev$/);

	const box = await text.boundingBox();
	if (!box) {
		throw new Error("the message has no box");
	}
	await page.mouse.move(box.x + 2, box.y + box.height / 2);
	await page.mouse.down();
	await page.mouse.move(box.x + 120, box.y + box.height / 2, { steps: 5 });
	await page.mouse.up();
	await expect
		.poll(() => page.evaluate(() => window.getSelection()?.toString() ?? ""))
		.not.toBe("");
	await expect(page).toHaveURL(/\/channels\/dev$/);
	await expect(thePanel(page)).toHaveCount(0);
});

test("⌘-click and a middle click open the thread in a new tab and leave this one alone", async ({
	page,
}) => {
	await page.goto("/channels/dev");
	const text = row(page).getByText("Starting on the agent CLI");

	const meta = page.waitForEvent("popup");
	await text.click({ modifiers: ["ControlOrMeta"] });
	const tab = await meta;
	await expect(tab).toHaveURL(/\/channels\/dev\/threads\/msg_root/);
	await tab.close();

	const middle = page.waitForEvent("popup");
	await text.click({ button: "middle" });
	await expect(await middle).toHaveURL(/\/channels\/dev\/threads\/msg_root/);
	await expect(page).toHaveURL(/\/channels\/dev$/);
});

test("the replies link stays a real link, and the row has no nested interactive role", async ({
	page,
}) => {
	await page.goto("/channels/dev");
	await expect(row(page).getByRole("link", { name: "1 reply" })).toHaveAttribute(
		"href",
		/\/channels\/dev\/threads\/msg_root/,
	);
	await expect(timeline(page).getByRole("button", { name: "Open thread" })).toHaveCount(0);
	await expect(timeline(page).getByRole("link", { name: "Open thread" })).toHaveCount(0);
});

test("j, k and enter still open a thread", async ({ page }) => {
	await page.goto("/channels/dev");
	await expect(timeline(page).getByRole("listitem")).toHaveCount(2);
	await page.keyboard.press("j");
	await page.keyboard.press("Enter");
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_root/);
});

test("a direct conversation opens a thread the same way", async ({ page }) => {
	const withBob = directConversation("spc_bob", [anna, bob], "2026-12-01T11:00:00Z");
	const note = message(
		"msg_dm",
		"msg_dm",
		bob,
		"Quick question about the agent CLI.",
		"2026-12-01T11:00:00Z",
	);
	const dm = { ...thread(note, 0, note.created_at), channel_id: "spc_bob" };
	await mockConversations(page, [withBob]);
	await mockConversationThreads(page, "spc_bob", [dm]);
	await mockThread(page, dm, [note]);
	await page.goto("/direct/spc_bob");

	await row(page).getByText("Quick question").click();
	await expect(page).toHaveURL(/\/direct\/spc_bob\/threads\/msg_dm/);
});
