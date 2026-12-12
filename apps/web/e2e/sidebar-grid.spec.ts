// The sidebar is one row grid (#653, docs/design/04-design-language.md, the sidebar): every row has a 16px slot and a
// label, and a level steps in by 16px, so one column holds every row of a level, in the sidebar and in the drawer.
// Level 0: slot at 8px, label at 32px; level 1: 24 and 48; level 2: 40 and 64. Hover and selection span the full width.

import type { components } from "../src/shared/api/schema.gen";
import { expect, type Locator, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	channel,
	directConversation,
	message,
	mockChannels,
	mockConversations,
	mockInbox,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockSidebarThreads,
	starSpaces,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type Swarm = components["schemas"]["Swarm"];

const dev = channel("dev");
const fix = {
	...thread(
		message("msg_fix", "msg_fix", bob, "Fix the build", "2026-12-01T13:00:00Z"),
		1,
		"2026-12-01T13:00:00Z",
	),
};

const swarm: Swarm = {
	id: "swm_1",
	agent: annasAgent,
	title: "Migrate the billing tests",
	channel_id: "spc_swarm",
	state: "working",
	max_sub_agents: 2,
	key_hash: "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
	sub_agents: [],
	created_at: "2026-12-01T10:00:00Z",
	updated_at: "2026-12-01T10:00:00Z",
};

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockLiveEventStream(page);
	await mockChannels(page, [dev]);
	await mockInbox(page, []);
	await mockConversations(page, [directConversation("spc_dm_bob", [anna, bob])]);
	await mockSidebarThreads(page, dev, () => ({ mine: [fix], active: [fix] }));
	await page.route(
		(url) => url.pathname === "/v1/swarms",
		(route) => route.fulfill({ json: { data: [swarm], next_cursor: null } }),
	);
});

/** The left edge of a row's slot and label, from the left edge of the sidebar's content. */
async function columns(row: Locator, edgeRow: Locator) {
	// Read the edge with the row (a drawer may still be sliding in).
	const edge = (await edgeRow.boundingBox())?.x ?? 0;
	const slot = await row.locator("[data-nav-slot]").first().boundingBox();
	const label = await row.locator("[data-nav-label]").first().boundingBox();
	if (!(slot && label)) {
		throw new Error("the row has no slot or label");
	}
	return { slot: slot.x - edge, label: label.x - edge };
}

const rowOf = (scope: Locator, name: string | RegExp) =>
	scope
		.locator("[data-nav-level]")
		.filter({ has: scope.page().getByText(name, { exact: typeof name === "string" }) })
		.first();

async function checkGrid(scope: Locator) {
	// The sidebar's padding: its content starts 8px in, so a row's own 8px of padding puts a level-0 slot at 8px.
	const edgeRow = scope.locator("[data-nav-level]").first();
	await scope.getByRole("button", { name: "Show threads in #dev" }).click();
	await expect(scope.getByRole("link", { name: "Fix the build" })).toBeVisible();

	const expected: Array<[string | RegExp, number, number]> = [
		["Inbox", 8, 32],
		[/Anna's agent|My agent/, 8, 32],
		["Sessions", 24, 48],
		["Swarms", 24, 48],
		["Migrate the billing tests", 40, 64],
		["Direct", 8, 32],
		["Bob", 24, 48],
		["Channels", 8, 32],
		["#dev", 24, 48],
		["Fix the build", 40, 64],
		["More in #dev", 40, 64],
	];
	for (const [name, slot, label] of expected) {
		const found = await columns(rowOf(scope, name), edgeRow);
		expect.soft(found, String(name)).toEqual({ slot, label });
	}
}

test("every sidebar row sits in the grid of its level", async ({ page }) => {
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/");
	const aside = page.locator("aside");
	await expect(aside.getByRole("link", { name: "Bob" })).toBeVisible();
	await expect(aside.getByRole("link", { name: "Migrate the billing tests" })).toBeVisible();
	await checkGrid(aside);
	await aside.screenshot({ path: screenshotPath("653-sidebar-light.png") });
	await page.evaluate(() => {
		document.documentElement.dataset.theme = "high-contrast";
	});
	await aside.screenshot({ path: screenshotPath("653-sidebar-high-contrast.png") });
	await page.evaluate(() => {
		document.documentElement.dataset.theme = "dark";
	});
	await aside.screenshot({ path: screenshotPath("653-sidebar-dark.png") });
});

test("every drawer row sits in the same grid, 44px high", async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto("/");
	await page.getByRole("button", { name: "Open navigation" }).click();
	const drawer = page.getByRole("dialog", { name: "Navigation" });
	await expect(drawer.getByRole("link", { name: "Bob" })).toBeVisible();
	await expect(drawer.getByRole("link", { name: "Migrate the billing tests" })).toBeVisible();
	await checkGrid(drawer);
	await page.screenshot({ path: screenshotPath("653-drawer-light.png") });
	const row = await rowOf(drawer, "Bob").boundingBox();
	expect(row?.height).toBeGreaterThanOrEqual(44);
});

test("hover and selection span the row's full width at every level", async ({ page }) => {
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/");
	const aside = page.locator("aside");
	await aside.getByRole("button", { name: "Show threads in #dev" }).click();
	const widths: number[] = [];
	for (const name of ["Inbox", "Sessions", "Fix the build"]) {
		const row = rowOf(aside, name);
		await row.hover();
		await expect(row).toHaveCSS("background-color", /^(?!rgba\(0, 0, 0, 0\))/);
		widths.push((await row.boundingBox())?.width ?? 0);
	}
	expect(new Set(widths.map(Math.round)).size).toBe(1);

	await aside.getByRole("link", { name: "Inbox" }).click();
	await page.mouse.move(700, 500);
	const selected = rowOf(aside, "Inbox");
	await expect(selected).toHaveCSS("background-color", /^(?!rgba\(0, 0, 0, 0\))/);
	expect(Math.round((await selected.boundingBox())?.width ?? 0)).toBe(Math.round(widths[0] ?? 0));
});

test("a Starred row sits in the grid: heading at level 0, rows at 1, a starred channel's threads at 2", async ({
	page,
}) => {
	await page.addInitScript(() => {
		localStorage.setItem(
			"ai-hub:ui-prefs",
			JSON.stringify({ folded: [], unfolded: ["starred:spc_dev"] }),
		);
	});
	await starSpaces(page, "spc_dev", "spc_dm_bob");
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/");
	const aside = page.locator("aside");
	await expect(aside.getByRole("link", { name: "Fix the build" })).toBeVisible();
	const edgeRow = aside.locator("[data-nav-level]").first();
	const starred = aside
		.locator("section")
		.filter({ has: page.getByRole("heading", { name: "Starred" }) });
	const expected: Array<[string | RegExp, number, number]> = [
		["Starred", 8, 32],
		["#dev", 24, 48],
		["Fix the build", 40, 64],
		["Bob", 24, 48],
	];
	for (const [name, slot, label] of expected) {
		const found = await columns(rowOf(starred, name), edgeRow);
		expect.soft(found, String(name)).toEqual({ slot, label });
	}
	await aside.screenshot({ path: screenshotPath("655-sidebar-starred.png") });
});

test("the drawer shows the Starred section too", async ({ page }) => {
	await starSpaces(page, "spc_dev", "spc_dm_bob");
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto("/");
	await page.getByRole("button", { name: "Open navigation" }).click();
	const drawer = page.getByRole("dialog", { name: "Navigation" });
	const headings = drawer.getByRole("heading", { level: 2 });
	await expect(headings.filter({ hasText: /^(Starred|Direct|Channels)$/ })).toHaveText([
		"Starred",
		"Direct",
		"Channels",
	]);
	const starred = drawer
		.locator("section")
		.filter({ has: page.getByRole("heading", { name: "Starred" }) });
	await expect(starred.getByRole("link")).toHaveText(["#dev", "Bob"]);
	// Starred is a shortcut: both are in Direct and Channels too (#682).
	await expect(drawer.getByRole("link", { name: "Bob" })).toHaveCount(2);
	await expect(drawer.getByRole("link", { name: "#dev" })).toHaveCount(2);
	await page.screenshot({ path: screenshotPath("655-drawer-starred.png") });
});
