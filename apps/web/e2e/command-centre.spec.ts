// The keyboard system (#213): the command centre on Ctrl/⌘+K, keybindings with chords and contexts, the keyboard help.

import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	channel,
	message,
	mockAnswerAsk,
	mockChannels,
	mockChannelThreads,
	mockEventStream,
	mockInbox,
	mockLiveEventStream,
	mockSearch,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";
import { quietPeriod } from "./settle";

type Ask = components["schemas"]["Ask"];
type InboxItem = components["schemas"]["InboxItem"];

const dev = channel("dev", "Building the hub with the hub");
const ops = channel("ops", "Keeping it running");
const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"Starting on the deploy plan.",
	"2026-12-01T10:05:00Z",
);

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await mockChannels(page, [dev, ops]);
	await mockChannelThreads(page, ops, []);
	await mockChannelThreads(page, dev, [thread(root, 0, root.created_at)]);
	await mockThread(page, thread(root, 0, root.created_at), [root]);
});

/** Opens a path and waits until the app (and so its key listener and the channels) is on screen. */
async function open(page: Page, path: string) {
	await page.goto(path);
	await expect(
		page.getByRole("navigation", { name: "Conversations" }).getByRole("link", { name: "#ops" }),
	).toBeVisible();
}

const palette = (page: Page) => page.getByRole("dialog", { name: "Command centre" });

/** Opens the command centre and waits until its search box has the focus, so typing reaches it. */
async function openPalette(page: Page) {
	await page.keyboard.press("Control+k");
	await expect(
		palette(page).getByRole("combobox", { name: "Search actions and places" }),
	).toBeFocused();
}

test("Ctrl+K opens the command centre; an action is found, run with enter, and remembered", async ({
	page,
}) => {
	await open(page, "/channels/dev");
	await expect(palette(page)).toBeHidden();

	await openPalette(page);
	await expect(palette(page).getByRole("option", { name: /Go to the inbox/ })).toBeVisible();
	await expect(palette(page).getByText("Recent")).toBeHidden();
	await page.screenshot({ path: screenshotPath("213-command-centre.png") });

	await page.keyboard.type("inbox");
	// The one action, then "Search threads and messages for …" last: a command, never a hit from the hub.
	await expect(palette(page).getByRole("option")).toHaveText([
		/Go to the inbox/,
		/Search threads and messages for “inbox”/,
	]);
	await page.keyboard.press("Enter");
	await expect(page).toHaveURL(/\/inbox$/);
	await expect(palette(page)).toBeHidden();

	await page.keyboard.press("Control+k");
	await expect(palette(page).getByText("Recent")).toBeVisible();
	// Search stays first, on its own (#687); the recents come right after the place's section.
	await expect(palette(page).getByRole("option").first()).toContainText(
		"Search threads and messages",
	);
	await expect(palette(page).getByRole("group", { name: "Recent" }).getByRole("option")).toHaveText(
		[/Go to the inbox/],
	);
});

/** The subheadings, in order: search's own section (#687) has none, its first child is its row. */
const headingsOf = (page: Page) =>
	palette(page)
		.locator('[role="group"]')
		.locator(':scope > :first-child:not([role="option"])')
		.allTextContents();

test("the idle root lists commands under subheadings, the place's section first, then the rest", async ({
	page,
}) => {
	await open(page, "/channels/dev/threads/msg_root");
	await openPalette(page);
	const labels = await headingsOf(page);
	// A thread inside a channel: its own section, then the channel's (#666).
	expect(labels.slice(0, 2)).toEqual(["This thread", "This channel"]);
	expect(labels).toContain("Navigation");
	expect(labels.at(-1)).toBe("Places");
	await expect(palette(page).getByRole("option", { name: /Go to the inbox/ })).toBeVisible();
	await page.screenshot({ path: screenshotPath("648-command-centre-groups.png") });
});

test("in a thread without a reaction picker, This thread starts with muting it, not closing a picker (#681)", async ({
	page,
}) => {
	await open(page, "/channels/dev/threads/msg_root");
	await openPalette(page);
	const own = palette(page).getByRole("group", { name: "This thread" }).getByRole("option");
	await expect(own.first()).toContainText("Mute or unmute the thread");
	await expect(
		palette(page).getByRole("option", { name: /Close the reaction picker/ }),
	).toHaveCount(0);
});

test("in a channel the first section is This channel, with its actions, not the list's Navigation (#666)", async ({
	page,
}) => {
	await open(page, "/channels/dev");
	// A selected thread row publishes the list's `j`/`k`: on screen, but not the place.
	await page.keyboard.press("j");
	await openPalette(page);
	expect((await headingsOf(page))[0]).toBe("This channel");
	await expect(
		palette(page).getByRole("option", { name: /Mute or unmute the channel/ }),
	).toBeVisible();
});

test("in the inbox the first section is Inbox, with the selected item's actions (#666)", async ({
	page,
}) => {
	const mention = message("msg_men", "msg_men", bob, "@anna can you look?", "2026-12-01T10:40:00Z");
	const item: InboxItem = {
		id: "inb_men",
		kind: "mention",
		state: "pending",
		recipient: anna,
		message_id: mention.id,
		thread_id: mention.thread_id,
		channel_id: dev.id,
		message: mention,
		created_at: mention.created_at,
		updated_at: mention.created_at,
	};
	await mockInbox(page, [item]);
	await page.goto("/inbox");
	await expect(page.getByRole("list", { name: "Inbox" }).getByRole("listitem")).toHaveCount(1);
	await page.keyboard.press("j");
	await openPalette(page);
	expect((await headingsOf(page))[0]).toBe("Inbox");
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`the command centre is wider than tall, ${theme} (#666)`, async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await open(page, "/channels/dev/threads/msg_root");
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await openPalette(page);
		const size = await palette(page).boundingBox();
		expect(size).not.toBeNull();
		expect((size?.width ?? 0) / (size?.height ?? 1)).toBeGreaterThanOrEqual(1.5);
		await page.screenshot({ path: screenshotPath(`666-command-centre-${theme}.png`) });
	});
}

test("typing makes one flat list without subheadings; each row's hint says its group", async ({
	page,
}) => {
	await open(page, "/channels/dev");
	await openPalette(page);
	await page.keyboard.type("inbox");
	const inbox = palette(page).getByRole("option", { name: /Go to the inbox/ });
	await expect(inbox).toContainText("Navigation");
	// No subheading: "Navigation" only appears inside the row's hint.
	await expect(palette(page).getByText("Navigation", { exact: true })).toHaveCount(1);
});

test("the root never searches: no thread or message hits and no /v1/search request, only the Search threads row", async ({
	page,
}) => {
	const asked = await mockSearch(page, () => ({ data: [] }));
	await open(page, "/channels/dev");
	await openPalette(page);
	await page.keyboard.type("migration");
	await expect(palette(page).getByRole("option")).toHaveText([
		/Search threads and messages for “migration”/,
	]);
	// Past the pause the old background search waited for.
	await quietPeriod(page, 60);
	expect(asked).toEqual([]);
});

test("the command centre finds places: a channel, a thread, an agent", async ({ page }) => {
	await open(page, "/");
	await openPalette(page);
	await page.keyboard.type("ops");
	await expect(palette(page).getByRole("option", { name: /#ops/ })).toBeVisible();
	await page.screenshot({ path: screenshotPath("213-command-centre-search.png") });
	// "Open settings" fuzzy-matches "ops" too, so pick the channel instead of running the best match.
	await palette(page).getByRole("option", { name: /#ops/ }).click();
	await expect(page).toHaveURL(/\/channels\/ops$/);
});

test("a chord runs an action: g then i goes to the inbox", async ({ page }) => {
	await mockInbox(page, []);
	await open(page, "/");
	await page.keyboard.press("g");
	await page.keyboard.press("i");
	await expect(page).toHaveURL(/\/inbox$/);
});

test("keys typed into a field run nothing, but Ctrl+K still opens the command centre", async ({
	page,
}) => {
	await open(page, "/channels/dev");
	// A field: the New thread form's title (a channel has no composer, #769).
	await page.keyboard.press("c");
	const title = page.getByRole("textbox", { name: "Title" });
	await title.focus();
	await page.keyboard.type("gi?");
	await expect(title).toHaveValue("gi?");
	await expect(page).toHaveURL(/\/channels\/dev$/);
	await expect(page.getByRole("dialog", { name: "Keyboard shortcuts" })).toBeHidden();

	await page.keyboard.press("Control+k");
	await expect(palette(page)).toBeVisible();
});

test("? opens the help on the place's section: a thread's group first (#666)", async ({ page }) => {
	await open(page, "/channels/dev/threads/msg_root");
	await page.keyboard.press("?");
	const help = page.getByRole("dialog", { name: "Keyboard shortcuts" });
	await expect(help.getByRole("region").nth(0)).toContainText("Thread");
});

test("? shows the keyboard help with every action and its keys", async ({ page }) => {
	await open(page, "/me");
	await page.keyboard.press("?");
	const help = page.getByRole("dialog", { name: "Keyboard shortcuts" });
	await expect(help).toBeVisible();
	const inbox = help.getByRole("listitem").filter({ hasText: "Go to the inbox" });
	await expect(inbox.locator("kbd")).toHaveText(["G", "I"]);
	// One section per group, in the command centre's order; a row says where its keys work when not everywhere.
	await expect(help.getByRole("region")).toHaveText([
		/^Navigation/,
		/^Thread/,
		/^Channel/,
		/^Inbox and asks/,
		/^Scheduled messages/,
		/^Designs/,
		/^Diff/,
		/^Agent/,
		/^Extensions/,
		/^Composer/,
		/^Preferences/,
		/^App/,
	]);
	await expect(
		help
			.getByRole("region", { name: "Thread" })
			.getByRole("listitem")
			.filter({ hasText: "In a thread" })
			.first(),
	).toBeVisible();
	await page.screenshot({ path: screenshotPath("213-keyboard-help.png") });

	await page.keyboard.press("Escape");
	await expect(help).toBeHidden();
});

test("in a thread Esc closes it and [ hides the thread list", async ({ page }) => {
	await open(page, "/channels/dev/threads/msg_root");
	const list = page.getByRole("navigation", { name: "Threads" });
	await expect(list).toBeVisible();

	await page.keyboard.press("[");
	await expect(list).toBeHidden();
	await page.keyboard.press("[");
	await expect(list).toBeVisible();

	await page.keyboard.press("Escape");
	await expect(page).toHaveURL(/\/channels\/dev$/);
});

test("the sidebar's search button runs the same action as the keys", async ({ page }) => {
	await open(page, "/");
	await page.getByRole("button", { name: /Search…/ }).click();
	await expect(palette(page)).toBeVisible();
});

test("an ask in the inbox is approved with a key while it has focus", async ({ page }) => {
	await mockLiveEventStream(page);
	const question = {
		...message("msg_ask", "msg_ask", bob, "Merge the migration?", "2026-12-01T10:31:00Z"),
		channel_id: "spc_unit",
	};
	const ask: Ask = {
		id: "ask_merge",
		kind: "approve",
		state: "open",
		question: question.body,
		options: ["approve", "deny"],
		asked_by: bob,
		asked_for: [anna],
		message_id: question.id,
		thread_id: question.thread_id,
		channel_id: question.channel_id,
		expires_at: "2026-12-02T10:31:00Z",
		answer: null,
		answered_at: null,
		created_at: question.created_at,
	};
	const item: InboxItem = {
		id: "inb_ask",
		kind: "ask",
		state: "pending",
		recipient: anna,
		message_id: question.id,
		thread_id: question.thread_id,
		channel_id: question.channel_id,
		message: question,
		ask,
		created_at: question.created_at,
		updated_at: question.created_at,
	};
	await mockInbox(page, [item]);
	const answers = await mockAnswerAsk(page);

	await page.clock.install();
	await page.goto("/inbox");
	const entry = page.getByRole("list", { name: "Inbox" }).getByRole("listitem");
	await entry.getByRole("button", { name: "Deny" }).focus();
	await page.keyboard.press("a");

	await page.clock.runFor(5000); // past the undo window
	await expect.poll(() => answers.length).toBe(1);
	expect(new URL(answers[0]?.url() ?? "").pathname).toBe("/v1/asks/ask_merge/answer");
	expect(answers[0]?.postDataJSON()).toMatchObject({ answer: "approve" });
});

test("ask keys do nothing without a focused ask", async ({ page }) => {
	await mockInbox(page, []);
	const answers = await mockAnswerAsk(page);
	await page.goto("/inbox");
	await page.keyboard.press("a");
	await page.keyboard.press("d");
	await expect(page).toHaveURL(/\/inbox$/);
	expect(answers).toHaveLength(0);
});
