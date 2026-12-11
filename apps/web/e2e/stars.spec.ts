// Stars live on the hub (#654, #663): starring in one browser shows in the others at once, and a browser that still
// has local stars moves them once.
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	bob,
	channel,
	directConversation,
	mockChannels,
	mockConversations,
	mockInbox,
	mockLiveEventStream,
	mockQuietReads,
	mockServerInfo,
	mockSession,
	starLocally,
	starRequests,
	starSet,
	starSpaces,
} from "./hub-mocks";

const dev = channel("dev");
const ops = channel("ops");
const talk = directConversation("spc_dm_bob", [anna, bob], "2026-12-01T12:00:00Z");

async function openBrowser(page: Page) {
	await page.setViewportSize({ width: 1440, height: 900 });
	const stream = await mockLiveEventStream(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev, ops]);
	await mockConversations(page, [talk]);
	await mockInbox(page, []);
	return stream;
}

const nav = (page: Page) => page.getByRole("navigation", { name: "Conversations" });
const starred = (page: Page) =>
	nav(page)
		.locator("section")
		.filter({ has: page.getByRole("heading", { level: 2, name: "Starred", exact: true }) });

test("starring in one browser shows in another one without a reload", async ({ page, context }) => {
	const first = await openBrowser(page);
	const other = await context.newPage();
	await mockQuietReads(other);
	const second = await openBrowser(other);
	await page.goto("/");
	await other.goto("/");
	await expect(nav(other).getByRole("link", { name: "#ops" })).toBeVisible();
	await expect(starred(other)).toHaveCount(0);

	await nav(page).getByRole("button", { name: "Star #ops" }).click();
	// At once in the browser that starred it …
	await expect(starred(page).getByRole("link", { name: "#ops" })).toBeVisible();
	await expect.poll(() => starRequests(page)).toEqual(["channel spc_ops true"]);

	// … and the hub tells the others on the event stream.
	first.publish(starSet(1, "spc_ops", true));
	second.publish(starSet(1, "spc_ops", true));
	await expect(starred(other).getByRole("link", { name: "#ops" })).toBeVisible();

	await nav(other).getByRole("button", { name: "Star Bob" }).click();
	await expect(starred(other).getByRole("link")).toHaveText(["#ops", "Bob"]);
	await expect.poll(() => starRequests(other)).toEqual(["direct spc_dm_bob true"]);
	first.publish(starSet(2, "spc_dm_bob", true));
	await expect(starred(page).getByRole("link")).toHaveText(["#ops", "Bob"]);

	// Unstarring follows the same way.
	await starred(page).getByRole("button", { name: "Unstar #ops" }).click();
	await expect(starred(page).getByRole("link")).toHaveText(["Bob"]);
	second.publish(starSet(3, "spc_ops", false));
	await expect(starred(other).getByRole("link")).toHaveText(["Bob"]);
	await other.close();
});

test("a browser with old local stars moves them once, and keeps none", async ({ page }) => {
	// The hub already has #ops starred (another browser did): it is not sent again. A name is an old entry.
	await starSpaces(page, "spc_ops");
	await starLocally(page, "spc_dev", "ops", "spc_dm_bob", "spc_gone");
	await openBrowser(page);

	await page.goto("/");
	await expect(starred(page).getByRole("link")).toHaveText(["#dev", "#ops", "Bob"]);
	await expect
		.poll(() => starRequests(page))
		.toEqual(["channel spc_dev true", "direct spc_dm_bob true"]);
	await expect
		.poll(() =>
			page.evaluate(() =>
				Object.keys(localStorage)
					.filter((key) => (localStorage.getItem(key) ?? "").includes("starred"))
					.join(","),
			),
		)
		.toBe("");

	// A reload reads the hub's stars and sends nothing more.
	await page.reload();
	await expect(starred(page).getByRole("link")).toHaveText(["#dev", "#ops", "Bob"]);
	await expect(nav(page).getByRole("heading", { level: 2, name: "Channels" })).toBeVisible();
	expect(starRequests(page)).toEqual(["channel spc_dev true", "direct spc_dm_bob true"]);
});
