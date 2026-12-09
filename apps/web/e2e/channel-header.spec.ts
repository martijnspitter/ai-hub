// The channel header (#604): title · repo tag · star … agents present · bell · menu (⋯), the menu last. The repo tag opens
// the repo picker; a channel without a repo offers "No repo · Set repo" to members and nothing to others. At 390 px the tag
// truncates, the agents are a count and the menu stays last.

import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	channel,
	directConversation,
	message,
	mockChannels,
	mockChannelThreads,
	mockConversations,
	mockConversationThreads,
	mockListAgents,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	otherChannel,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const withRepo = {
	...channel("dev", "Building the hub"),
	repo: "github.com/acme/a-rather-long-repository-name",
};
const root = message("msg_root", "msg_root", anna, "Hello", "2026-12-01T10:05:00Z");
const bobsAgent = {
	type: "agent" as const,
	id: "agt_bob",
	handle: "bob/agent",
	display_name: "Bob's agent",
};

const header = (page: Page, name: string) => page.getByRole("region", { name });
const tag = (page: Page) => page.getByTestId("channel-repo-tag");
const palette = (page: Page) => page.getByRole("dialog", { name: "Command centre" });

/** The header's controls, left to right, as their accessible names. */
async function controls(page: Page, name: string) {
	return header(page, name)
		.locator("header")
		.getByRole("button")
		.evaluateAll((buttons) =>
			buttons.map((button) => button.getAttribute("aria-label") ?? button.textContent ?? ""),
		);
}

test.beforeEach(async ({ page }) => {
	await page.setViewportSize({ width: 1440, height: 900 });
	await mockServerInfo(page);
	await mockSession(page);
	await mockLiveEventStream(page);
	await mockListAgents(page, [
		{
			agent: {
				id: annasAgent.id,
				kind: "personal",
				handle: annasAgent.handle,
				display_name: annasAgent.display_name,
				owner_user_id: anna.id,
				created_at: "2026-12-01T10:00:00Z",
			},
			on_behalf_of: anna,
			description: "",
			expertise: "",
			tags: [],
			repos: ["github.com/acme/a-rather-long-repository-name"],
		},
	]);
});

test("the tag follows the title and opens the repo picker; the menu is the header's last control", async ({
	page,
}) => {
	await mockChannels(page, [withRepo]);
	await mockChannelThreads(page, withRepo, [thread(root, 0, root.created_at)]);
	await page.goto("/channels/dev");

	await expect(tag(page)).toHaveText("acme/a-rather-long-repository-name");
	await expect(tag(page)).toHaveAttribute(
		"title",
		"Threads in this channel work in acme/a-rather-long-repository-name",
	);
	const title = await header(page, "#dev").getByRole("heading", { name: "#dev" }).boundingBox();
	expect((await tag(page).boundingBox())?.x ?? 0).toBeGreaterThan(title?.x ?? 0);

	const names = await controls(page, "#dev");
	expect(names[0]).toMatch(/^Channel repo: /);
	expect(names.at(-1)).toBe("Channel #dev");
	// Title · tag · star … bell · menu.
	expect(names).toHaveLength(4);

	await tag(page).click();
	await expect(palette(page).getByText("Channel repo", { exact: true })).toBeVisible();
	await expect(palette(page).getByRole("listbox")).toBeVisible();
});

test("a channel without a repo offers to set one to a member, and shows nothing to a viewer", async ({
	page,
}) => {
	const dev = channel("dev");
	const elsewhere = otherChannel("ops");
	await mockChannels(page, [dev, elsewhere]);
	await mockChannelThreads(page, dev, []);
	await mockChannelThreads(page, elsewhere, []);

	await page.goto("/channels/dev");
	await expect(tag(page)).toHaveText("No repo · Set repo");
	await expect(tag(page)).toHaveAccessibleName("No repo. Set the channel's repo");
	await tag(page).click();
	await expect(palette(page).getByText("Channel repo", { exact: true })).toBeVisible();
	await page.keyboard.press("Escape");

	await page.goto("/channels/ops");
	await expect(header(page, "#ops")).toBeVisible();
	await expect(tag(page)).toHaveCount(0);
});

test("a direct conversation has the same order without a repo tag", async ({ page }) => {
	const conversation = directConversation("spc_bob", [anna, bobsAgent], "2026-12-01T11:00:00Z");
	await mockChannels(page, []);
	await mockConversations(page, [conversation]);
	await mockConversationThreads(page, "spc_bob", []);
	await page.goto("/direct/spc_bob");

	const region = header(page, "Bob's agent");
	await expect(region).toBeVisible();
	await expect(tag(page)).toHaveCount(0);
	const star = await region.getByRole("button", { name: /star/i }).boundingBox();
	const menus = await region.locator("header").getByRole("button").last().boundingBox();
	expect((menus?.x ?? 0) >= (star?.x ?? 0)).toBe(true);
});

test("at 390 px the header fits, the tag truncates and the menu is last", async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await mockChannels(page, [withRepo]);
	await mockChannelThreads(page, withRepo, []);
	await page.goto("/channels/dev");

	await expect(tag(page)).toBeVisible();
	const names = await controls(page, "#dev");
	expect(names.at(-1)).toBe("Channel #dev");
	const menu = await header(page, "#dev")
		.getByRole("button", { name: "Channel #dev" })
		.boundingBox();
	expect((menu?.x ?? 0) + (menu?.width ?? 0)).toBeLessThanOrEqual(390);
	const box = await tag(page).boundingBox();
	expect((box?.x ?? 0) + (box?.width ?? 0)).toBeLessThanOrEqual(menu?.x ?? 0);
	expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(
		true,
	);
	await page.screenshot({ path: screenshotPath("604-channel-header-narrow.png") });
});

test("at 390 px the agents of a conversation are a count", async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	const conversation = directConversation("spc_bob", [anna, bobsAgent], "2026-12-01T11:00:00Z");
	await mockChannels(page, []);
	await mockConversations(page, [conversation]);
	await mockConversationThreads(page, "spc_bob", []);
	await page.goto("/direct/spc_bob");
	await expect(page.getByTestId("agents-count")).toHaveText("Agents: 1");
});
