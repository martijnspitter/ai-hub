// The sidebar holds your conversations (#282, docs/design/05-information-architecture.md §6): the last 10 direct
// conversations (older unread ones too), every channel you are in, "New" and "+" open pickers. No "All" pages.
import { expect, type Page, test } from "@playwright/test";
import type { components } from "../src/shared/api/schema.gen";
import {
	anna,
	channel,
	directConversation,
	memberJoined,
	message,
	mockChannels,
	mockChannelThreads,
	mockConversations,
	mockConversationThreads,
	mockCreateChannel,
	mockCreateConversation,
	mockInbox,
	mockJoinChannel,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockUsers,
	otherChannel,
	starSpaces,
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
	const dialog = page.getByRole("dialog", { name: "New conversation" });
	await dialog.getByRole("textbox", { name: "Search people and agents" }).fill("person11");
	await dialog.getByRole("button", { name: /^Person 11\s*@person11/ }).click();

	await expect(page).toHaveURL(/\/direct\/spc_dm_11$/);
	await expect(dialog).toHaveCount(0);
	// Once open it stays in the sidebar, so it never vanishes under you.
	await expect(nav(page).getByRole("link", { name: "Person 11" })).toHaveAttribute(
		"aria-current",
		"page",
	);
});

test("an old unread conversation stays visible, and a starred one is pinned first", async ({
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

	await expect(dmLinks(page)).toHaveCount(11);
	await expect(dmLinks(page).first()).toHaveText("Person 4");
	const oldest = nav(page).getByRole("link", { name: /Person 11/ });
	await expect(oldest).toBeVisible();
	await expect(oldest.getByLabel("1 unread")).toBeVisible();
	await expect(oldest.getByText("Person 11")).toHaveClass(/font-semibold/);
});

test("the New picker finds people and agents, j/k move through them and enter opens", async ({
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
	const dialog = page.getByRole("dialog", { name: "New conversation" });
	const rows = dialog.getByRole("list", { name: "People and agents" }).getByRole("listitem");
	await expect(rows.first()).toBeVisible();

	await dialog.getByRole("textbox", { name: "Search people and agents" }).fill("person0");
	await expect(rows).toHaveCount(18);
	await page.keyboard.press("ArrowDown");
	await expect(rows.first()).toHaveAttribute("aria-current", "true");
	await page.keyboard.press("j");
	await expect(rows.nth(1)).toHaveAttribute("aria-current", "true");
	await page.keyboard.press("j");
	await page.keyboard.press("k");
	await expect(rows.nth(1)).toHaveAttribute("aria-current", "true");
	// The page behind waits: a chord does not navigate while the picker is open.
	await page.keyboard.press("g");
	await page.keyboard.press("i");
	await expect(page).toHaveURL(/\/$/);

	await page.keyboard.press("Enter");
	await expect(page).toHaveURL(/\/direct\/spc_dm_1$/);
	expect(created[0]?.postDataJSON()).toEqual({ participants: ["person01/agent"] });
});

test("Channels lists every channel you are in, alphabetically; + joins one you are not in", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	const ops = otherChannel("ops", "Running the hub", 4);
	await mockChannels(page, [channel("random"), channel("dev"), ops, otherChannel("secret-club")]);
	const joins = await mockJoinChannel(page, ops);
	await mockChannelThreads(page, { ...ops, is_member: true }, []);

	await page.goto("/");
	await expect(nav(page).getByRole("link", { name: /^#/ })).toHaveText(["#dev", "#random"]);
	await expect(nav(page).getByRole("link", { name: /All channels/ })).toHaveCount(0);

	await nav(page).getByRole("button", { name: "Browse, join or create channels" }).click();
	const dialog = page.getByRole("dialog", { name: "Channels" });
	const rows = dialog.getByRole("list", { name: "Channels you can join" }).getByRole("listitem");
	await expect(rows).toHaveText(["#opsRunning the hub", "#secret-club2 members"]);
	await dialog.getByRole("textbox", { name: "Search or name a channel" }).fill("ops");
	await expect(rows).toHaveCount(1);
	await dialog.getByRole("button", { name: /#ops/ }).click();

	await expect(page).toHaveURL(/\/channels\/ops$/);
	expect(joins).toHaveLength(1);
	stream.publish(memberJoined(1, "ops", anna));
	await expect(nav(page).getByRole("link", { name: /^#/ })).toHaveText(["#dev", "#ops", "#random"]);
});

test("+ creates a channel from the typed name, j/k and enter work in the list", async ({
	page,
}) => {
	await mockChannels(page, [channel("dev"), otherChannel("ops"), otherChannel("random")]);
	const created = channel("release-notes");
	const posts = await mockCreateChannel(page, created);
	await mockChannelThreads(page, created, []);

	await page.goto("/");
	await expect(nav(page).getByRole("link", { name: "#dev" })).toBeVisible();
	await page.keyboard.press("g");
	await page.keyboard.press("c");
	const dialog = page.getByRole("dialog", { name: "Channels" });
	const rows = dialog.getByRole("list", { name: "Channels you can join" }).getByRole("listitem");
	await expect(rows).toHaveCount(2);
	// The keys are handled inside the dialog: wait until the search box has the focus before sending them.
	await expect(dialog.getByRole("textbox", { name: "Search or name a channel" })).toBeFocused();
	await page.keyboard.press("ArrowDown");
	await expect(rows.first()).toHaveAttribute("aria-current", "true");
	await page.keyboard.press("j");
	await expect(rows.nth(1)).toHaveAttribute("aria-current", "true");
	await page.keyboard.press("k");
	await expect(rows.first()).toHaveAttribute("aria-current", "true");

	await dialog.getByRole("textbox", { name: "Search or name a channel" }).fill("Release Notes");
	await expect(rows).toHaveText([/^Create #release-notes/]);
	await dialog.getByRole("textbox", { name: "Search or name a channel" }).press("Enter");

	await expect(page).toHaveURL(/\/channels\/release-notes$/);
	expect(posts[0]?.postDataJSON()).toEqual({ name: "release-notes" });
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`screenshots in ${theme}: the sidebar and both pickers`, async ({ page }) => {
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
		await expect(dmLinks(page)).toHaveCount(10);
		await page.evaluate((value) => {
			document.documentElement.dataset.theme = value;
		}, theme);
		await page.screenshot({ path: screenshotPath(`282-sidebar-${theme}.png`) });

		await nav(page).getByRole("button", { name: "Browse, join or create channels" }).click();
		await expect(page.getByRole("dialog", { name: "Channels" })).toBeVisible();
		await page.screenshot({ path: screenshotPath(`282-channels-picker-${theme}.png`) });
		await page.keyboard.press("Escape");

		await nav(page).getByRole("button", { name: "New conversation" }).click();
		await expect(page.getByRole("dialog", { name: "New conversation" })).toBeVisible();
		await page.screenshot({ path: screenshotPath(`282-new-picker-${theme}.png`) });
	});
}
