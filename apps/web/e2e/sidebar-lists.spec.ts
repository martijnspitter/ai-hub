// The sidebar holds your conversations (#282, docs/design/05-information-architecture.md §6): the last 10 direct
// conversations (older unread ones too), every channel you are in, "New" opens the command centre's people view, channels are browsed in the command centre (channels-view.spec.ts). No "All" pages.

import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	channel,
	directConversation,
	message,
	mockChannels,
	mockChannelThreads,
	mockConversations,
	mockConversationThreads,
	mockCreateConversation,
	mockInbox,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockSidebarThreads,
	mockUsers,
	otherChannel,
	starSpaces,
	thread,
	user,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type Actor = components["schemas"]["Actor"];

const person = (n: number): Actor => {
	const handle = `person${String(n).padStart(2, "0")}`;
	return { type: "user", id: `usr_${handle}`, handle, display_name: `Person ${n}` };
};
const people = Array.from({ length: 11 }, (_, index) => person(index + 1));

// Person 1 is the most recent conversation, Person 11 the oldest.
const conversations = people.map((who, index) =>
	directConversation(
		`spc_dm_${index + 1}`,
		[anna, who],
		`2026-12-01T${String(20 - index).padStart(2, "0")}:00:00Z`,
	),
);

const nav = (page: Page) => page.getByRole("navigation", { name: "Conversations" });
const section = (page: Page, name: string) =>
	nav(page)
		.locator("section")
		.filter({ has: page.getByRole("heading", { level: 2, name, exact: true }) });
const starred = (page: Page) => section(page, "Starred");
const direct = (page: Page) => section(page, "Direct");
const dmLinks = (page: Page) => nav(page).getByRole("link", { name: /^Person / });

test.beforeEach(async ({ page }) => {
	await page.setViewportSize({ width: 1440, height: 900 });
	await mockServerInfo(page);
	await mockSession(page);
	await mockUsers(page, [user(anna), ...people.map(user)]);
});

test("Direct holds the 10 most recent conversations; the oldest is reached through New", async ({
	page,
}) => {
	await mockConversations(page, conversations);
	const withOldest = conversations[10];
	if (!withOldest) {
		throw new Error("11 conversations");
	}
	await mockCreateConversation(page, withOldest);
	await mockConversationThreads(page, "spc_dm_11", []);

	await page.goto("/");

	await expect(dmLinks(page)).toHaveCount(10);
	await expect(dmLinks(page).first()).toHaveText("Person 1");
	await expect(nav(page).getByRole("link", { name: "Person 11" })).toHaveCount(0);
	await expect(nav(page).getByRole("link", { name: /All direct/ })).toHaveCount(0);

	await nav(page).getByRole("button", { name: "New conversation" }).click();
	const palette = page.getByRole("dialog", { name: "Command centre" });
	await palette.getByRole("combobox", { name: "Search actions and places" }).fill("person11");
	await palette
		.getByRole("listbox")
		.getByRole("option", { name: /^Person 11\s*@person11/ })
		.click();

	await expect(page).toHaveURL(/\/direct\/spc_dm_11$/);
	await expect(palette).toHaveCount(0);
	// Once open it stays in the sidebar, so it never vanishes under you.
	await expect(nav(page).getByRole("link", { name: "Person 11" })).toHaveAttribute(
		"aria-current",
		"page",
	);
});

test("an old unread conversation stays visible, and a starred one is in Starred and in Direct", async ({
	page,
}) => {
	await starSpaces(page, "spc_dm_4");
	await mockConversations(page, conversations);
	const old = message(
		"msg_old",
		"msg_old",
		people[10] ?? anna,
		"Still there?",
		"2026-12-01T10:05:00Z",
	);
	await mockInbox(page, [
		{
			id: "inb_old",
			kind: "dm",
			state: "pending",
			recipient: anna,
			message_id: old.id,
			thread_id: old.thread_id,
			channel_id: "spc_dm_11",
			message: old,
			created_at: old.created_at,
			updated_at: old.created_at,
		},
	]);

	await page.goto("/");

	// Person 4 is in Starred and in Direct (a shortcut, #682): Direct holds the ten most recent (1–10, so 10 is in) and the unread one.
	await expect(dmLinks(page)).toHaveCount(12);
	await expect(dmLinks(page).first()).toHaveText("Person 4");
	await expect(starred(page).getByRole("link", { name: "Person 4" })).toBeVisible();
	await expect(direct(page).getByRole("link", { name: "Person 4" })).toBeVisible();
	const oldest = nav(page).getByRole("link", { name: /Person 11/ });
	await expect(oldest).toBeVisible();
	await expect(oldest.getByLabel("1 unread")).toBeVisible();
	await expect(oldest.getByText("Person 11")).toHaveClass(/font-semibold/);
});

test("New finds people and agents, the arrows move through them and enter opens", async ({
	page,
}) => {
	await mockConversations(page, conversations);
	const withFirst = conversations[0];
	if (!withFirst) {
		throw new Error("conversations");
	}
	const created = await mockCreateConversation(page, withFirst);
	await mockConversationThreads(page, "spc_dm_1", []);

	await page.goto("/");
	await expect(nav(page)).toBeVisible();
	await page.keyboard.press("g");
	await page.keyboard.press("d");
	const palette = page.getByRole("dialog", { name: "Command centre" });
	const box = palette.getByRole("combobox", { name: "Search actions and places" });
	const rows = palette.getByRole("listbox").getByRole("option");
	await expect(box).toBeFocused();
	await expect(rows.first()).toBeVisible();

	await box.fill("person01");
	await expect(rows).toHaveText([/^Person 1@person01/, /^Person 1's agent/, /^Person 10's agent/]);
	await expect(rows.first()).toHaveAttribute("data-highlighted", "");
	await page.keyboard.press("ArrowDown");
	await expect(rows.nth(1)).toHaveAttribute("data-highlighted", "");
	await page.keyboard.press("ArrowUp");
	await expect(rows.first()).toHaveAttribute("data-highlighted", "");
	// The page behind waits: a chord does not navigate while the command centre is open.
	await expect(page).toHaveURL(/\/$/);

	await page.keyboard.press("Enter");
	await expect(page).toHaveURL(/\/direct\/spc_dm_1$/);
	expect(created[0]?.postDataJSON()).toEqual({ participants: ["person01"] });
});

test("Channels lists every channel you are in, alphabetically; ones you are not in are left out", async ({
	page,
}) => {
	await mockLiveEventStream(page);
	await mockChannels(page, [
		channel("random"),
		channel("dev"),
		otherChannel("ops", "Running the hub", 4),
	]);

	await page.goto("/");
	await expect(nav(page).getByRole("link", { name: /^#/ })).toHaveText(["#dev", "#random"]);
	await expect(nav(page).getByRole("link", { name: /All channels/ })).toHaveCount(0);
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`screenshots in ${theme}: the sidebar`, async ({ page }) => {
		await starSpaces(page, "spc_dm_3", "spc_ops");
		await mockConversations(page, conversations);
		await mockChannels(page, [
			channel("dev"),
			channel("ops"),
			channel("random"),
			otherChannel("design", "Pixels and tokens", 5),
			otherChannel("release", "What ships when", 3),
		]);
		await page.goto("/");
		await expect(dmLinks(page)).toHaveCount(11);
		await page.evaluate((value) => {
			document.documentElement.dataset.theme = value;
		}, theme);
		await page.screenshot({ path: screenshotPath(`282-sidebar-${theme}.png`) });
	});
}

test.describe("the Starred section (#655)", () => {
	const dev = channel("dev");
	const ops = channel("ops");
	const sidebarThread = {
		...message("msg_ops", "msg_ops", people[0] ?? anna, "Ops thread", "2026-12-01T09:00:00Z"),
		channel_id: ops.id,
	};

	test.beforeEach(async ({ page }) => {
		await mockChannels(page, [dev, ops, channel("random")]);
		await mockConversations(page, conversations);
		await mockInbox(page, []);
	});

	test("there is no Starred section while nothing is starred", async ({ page }) => {
		await page.goto("/");
		await expect(page.getByRole("heading", { level: 2, name: "Direct" })).toBeVisible();
		await expect(page.getByRole("heading", { level: 2, name: "Starred" })).toHaveCount(0);
	});

	test("holds starred channels (alphabetical) then conversations (latest first), above Direct, and also in their own sections", async ({
		page,
	}) => {
		await starSpaces(page, "spc_dm_5", "spc_ops", "spc_dm_2", "spc_dev");
		await page.goto("/");

		const headings = nav(page).getByRole("heading", { level: 2 });
		await expect(headings).toHaveText(["Starred", "Direct", "Channels"]);
		await expect(starred(page).getByRole("link")).toHaveText([
			"#dev",
			"#ops",
			"Person 2",
			"Person 5",
		]);
		await expect(starred(page).getByRole("button", { name: /^Unstar / })).toHaveCount(4);
		// Also in their own sections, starred or not (#682): a starred conversation counts towards Direct's 10.
		await expect(direct(page).getByRole("link")).toHaveCount(10);
		await expect(direct(page).getByRole("link", { name: "Person 2" })).toBeVisible();
		await expect(section(page, "Channels").getByRole("link")).toHaveText([
			"#dev",
			"#ops",
			"#random",
		]);
		await expect(direct(page).getByRole("button", { name: "Unstar Person 2" })).toBeVisible();
		await expect(
			section(page, "Channels").getByRole("button", { name: "Unstar #dev" }),
		).toBeVisible();
	});

	test("unstarring or starring changes both rows at once", async ({ page }) => {
		await starSpaces(page, "spc_ops", "spc_dm_3");
		await page.goto("/");
		await starred(page).getByRole("button", { name: "Unstar #ops" }).click();
		await expect(starred(page).getByRole("link", { name: "#ops" })).toHaveCount(0);
		await expect(section(page, "Channels").getByRole("link", { name: "#ops" })).toBeVisible();
		await expect(
			section(page, "Channels").getByRole("button", { name: "Star #ops" }),
		).toBeVisible();

		await starred(page).getByRole("button", { name: "Unstar Person 3" }).click();
		// The last one leaves: the section is gone.
		await expect(page.getByRole("heading", { level: 2, name: "Starred" })).toHaveCount(0);
		await expect(direct(page).getByRole("link", { name: "Person 3" })).toBeVisible();

		await section(page, "Channels").getByRole("button", { name: "Star #dev" }).click();
		await expect(starred(page).getByRole("link", { name: "#dev" })).toBeVisible();
	});

	test("folds like the others, remembered, and a starred channel unfolds its threads", async ({
		page,
	}) => {
		await starSpaces(page, "spc_ops");
		await mockSidebarThreads(page, ops, () => ({
			mine: [{ ...thread(sidebarThread, 0, sidebarThread.created_at), channel_name: "ops" }],
			active: [{ ...thread(sidebarThread, 0, sidebarThread.created_at), channel_name: "ops" }],
		}));
		await page.goto("/");

		await starred(page).getByRole("button", { name: "Show threads in #ops" }).click();
		await expect(starred(page).getByRole("link", { name: "Ops thread" })).toBeVisible();
		// The fold is the row's own: the Channels copy stays folded.
		await expect(section(page, "Channels").getByRole("link", { name: "Ops thread" })).toHaveCount(
			0,
		);
		await section(page, "Channels").getByRole("button", { name: "Show threads in #ops" }).click();
		await expect(section(page, "Channels").getByRole("link", { name: "Ops thread" })).toBeVisible();
		await starred(page).getByRole("button", { name: "Hide threads in #ops" }).click();
		await expect(starred(page).getByRole("link", { name: "Ops thread" })).toHaveCount(0);
		await expect(section(page, "Channels").getByRole("link", { name: "Ops thread" })).toBeVisible();
		await starred(page).getByRole("button", { name: "Show threads in #ops" }).click();

		const fold = nav(page).getByRole("button", { name: "Fold or open Starred" });
		await fold.click();
		await expect(starred(page).getByRole("link")).toHaveCount(0);
		await page.reload();
		await expect(nav(page).getByRole("button", { name: "Fold or open Starred" })).toHaveAttribute(
			"aria-expanded",
			"false",
		);
	});

	test("j and k run through Starred, then Direct, then Channels, each copy a row of its own", async ({
		page,
	}) => {
		await starSpaces(page, "spc_ops", "spc_dm_4");
		await page.goto("/");
		await starred(page).getByRole("link", { name: "#ops" }).focus();
		const selected = nav(page).locator('[aria-current="true"]');
		await expect(selected).toHaveCount(1);
		await expect(starred(page).locator('[aria-current="true"]')).toContainText("#ops");
		await page.keyboard.press("j");
		await expect(starred(page).locator('[aria-current="true"]')).toContainText("Person 4");
		await page.keyboard.press("j");
		await expect(direct(page).locator('[aria-current="true"]')).toContainText("Person 1");
		await page.keyboard.press("k");
		await page.keyboard.press("k");
		await expect(starred(page).locator('[aria-current="true"]')).toContainText("#ops");
		// Down to the Channels copy: through the 10 direct rows, then #dev, #ops.
		for (let step = 0; step < 13; step++) {
			await page.keyboard.press("j");
		}
		await expect(section(page, "Channels").locator('[aria-current="true"]')).toContainText("#ops");
		await expect(selected).toHaveCount(1);
	});

	test("⌘K offers Star and Unstar in a channel and in a conversation", async ({ page }) => {
		await mockChannelThreads(page, dev, []);
		await mockConversationThreads(page, "spc_dm_2", []);
		await page.goto("/channels/dev");
		await expect(page.getByRole("heading", { level: 1, name: "#dev" })).toBeVisible();
		await page.keyboard.press("ControlOrMeta+k");
		const palette = page.getByRole("dialog", { name: "Command centre" });
		await palette.getByRole("combobox", { name: "Search actions and places" }).fill("star");
		await palette.getByRole("option", { name: /Star or unstar this space/ }).click();
		await expect(starred(page).getByRole("link", { name: "#dev" })).toBeVisible();

		await page.goto("/direct/spc_dm_2");
		await expect(page.getByRole("heading", { level: 1, name: "Person 2" })).toBeVisible();
		await page.keyboard.press("ControlOrMeta+k");
		await palette.getByRole("combobox", { name: "Search actions and places" }).fill("star");
		await palette.getByRole("option", { name: /Star or unstar this space/ }).click();
		await expect(starred(page).getByRole("link")).toHaveText(["#dev", "Person 2"]);
	});
});
