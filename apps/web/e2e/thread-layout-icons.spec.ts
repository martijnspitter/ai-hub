// The thread's two layout toggles are icon buttons where they belong (#546): the threads rail has its own, the thread
// header brings the rail back, and the panel toggle sits at the right end of the header at every width.
import { expect, type Page, test } from "./fixtures";
import {
	annasAgent,
	bob,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	mockThreadOverview,
	overviewOf,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const dev = channel("dev", "Building the hub with the hub");
const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"## Plan for #546",
	"2026-12-01T10:05:00Z",
);
const reply = message("msg_reply", "msg_root", bob, "Looks good to me.", "2026-12-01T10:30:00Z");

const pane = (page: Page) => page.getByRole("region", { name: "Thread" });
const rail = (page: Page) => page.getByRole("navigation", { name: "Threads" });
const panel = (page: Page) => page.getByRole("complementary", { name: "Overview" });

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 1, reply.created_at)]);
	await mockThread(page, thread(root, 1, reply.created_at), [root, reply]);
	await mockThreadOverview(page, "msg_root", () =>
		overviewOf("msg_root", { participants: [annasAgent, bob] }),
	);
});

test.describe("the threads rail toggle", () => {
	test("the rail's icon hides it and the header's icon brings it back, as [ does", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await page.goto("/channels/dev/threads/msg_root");
		await expect(rail(page)).toBeVisible();
		// Only while the rail is hidden does the header carry the icon.
		await expect(pane(page).getByRole("button", { name: "Show threads" })).toHaveCount(0);

		await rail(page).getByRole("button", { name: "Hide threads" }).click();
		await expect(rail(page)).toHaveCount(0);
		const show = pane(page).getByRole("button", { name: "Show threads" });
		await expect(show).toHaveAttribute("aria-expanded", "false");
		await page.screenshot({ path: screenshotPath("546-rail-hidden.png") });

		await show.click();
		await expect(rail(page)).toBeVisible();

		await page.keyboard.press("[");
		await expect(rail(page)).toHaveCount(0);
		await page.keyboard.press("[");
		await expect(rail(page)).toBeVisible();
	});

	test("the tooltips name the icon and its key", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await page.goto("/channels/dev/threads/msg_root");
		await rail(page).getByRole("button", { name: "Hide threads" }).hover();
		await expect(page.getByText("Hide threads · [", { exact: true })).toBeVisible();
		await page.keyboard.press("[");
		await pane(page).getByRole("button", { name: "Show threads" }).hover();
		await expect(page.getByText("Show threads · [", { exact: true })).toBeVisible();
	});
});

test.describe("the panel toggle", () => {
	// Hide lives in the Overview itself, Show at the right end of the thread header (#605).
	const toggle = (page: Page, name: "Hide the Overview" | "Show the Overview") =>
		(name === "Hide the Overview" ? panel(page) : pane(page)).getByRole("button", { name });

	test("at 1440px it hides and shows the panel, as ] does, and the choice survives a reload", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await page.goto("/channels/dev/threads/msg_root");
		await expect(panel(page)).toBeVisible();
		await expect(toggle(page, "Hide the Overview")).toHaveAttribute("aria-expanded", "true");

		await toggle(page, "Hide the Overview").click();
		await expect(panel(page)).toBeHidden();
		await expect(toggle(page, "Show the Overview")).toHaveAttribute("aria-expanded", "false");
		await page.screenshot({ path: screenshotPath("546-panel-hidden.png") });

		await page.reload();
		await expect(pane(page)).toBeVisible();
		await expect(panel(page)).toBeHidden();
		await expect(toggle(page, "Show the Overview")).toBeVisible();

		await toggle(page, "Show the Overview").click();
		await expect(panel(page)).toBeVisible();

		await page.keyboard.press("]");
		await expect(panel(page)).toBeHidden();
		await page.keyboard.press("]");
		await expect(panel(page)).toBeVisible();
		await expect(page).not.toHaveURL(/panel=/);
	});

	test("the old ?panel=thread redirects to ?panel=overview, and ⌘K finds the Overview (#600)", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await page.goto("/channels/dev/threads/msg_root?panel=thread");
		await expect(page).toHaveURL(/\?panel=overview$/);
		await expect(panel(page)).toBeVisible();

		await page.goto("/channels/dev/threads/msg_root");
		await expect(pane(page)).toBeVisible();
		await page.keyboard.press("Control+k");
		const palette = page.getByRole("dialog", { name: "Command centre" });
		await palette
			.getByRole("combobox", { name: "Search actions, places and messages" })
			.fill("Overview");
		await expect(palette.getByRole("option", { name: /Show or hide the Overview/ })).toBeVisible();
	});

	test("an explicit ?panel=overview shows the panel at 1440px even after it was hidden, and hiding it again drops it", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await page.goto("/channels/dev/threads/msg_root");
		await toggle(page, "Hide the Overview").click();
		await expect(panel(page)).toBeHidden();

		await page.goto("/channels/dev/threads/msg_root?panel=overview");
		await expect(panel(page)).toBeVisible();
		await expect(toggle(page, "Hide the Overview")).toHaveAttribute("aria-expanded", "true");

		// Toggling updates both: the URL loses `?panel=` and the preference says hidden.
		await toggle(page, "Hide the Overview").click();
		await expect(page).not.toHaveURL(/panel=/);
		await expect(panel(page)).toBeHidden();
		await page.reload();
		await expect(panel(page)).toBeHidden();

		// Without `?panel=` the remembered preference decides again.
		await toggle(page, "Show the Overview").click();
		await expect(panel(page)).toBeVisible();
		await page.reload();
		await expect(panel(page)).toBeVisible();
	});

	test("hide is in the Overview's Summary header and the header has no Overview icon while it is shown; show is the header's last control while hidden (#605)", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await page.goto("/channels/dev/threads/msg_root");
		const header = pane(page).locator("header").first();
		await expect(panel(page)).toBeVisible();
		await expect(header.getByRole("button", { name: /the Overview$/ })).toHaveCount(0);
		const hide = panel(page).getByRole("region", { name: "Summary" }).getByRole("button", {
			name: "Hide the Overview",
		});
		await expect(hide).toBeVisible();
		await hide.hover();
		await expect(page.getByText("Hide the Overview · ]", { exact: true })).toBeVisible();
		await page.screenshot({ path: screenshotPath("605-hide-in-overview.png") });
		await hide.click();
		await expect(panel(page)).toBeHidden();
		await expect(header.getByRole("button").last()).toHaveAccessibleName("Show the Overview");
		await header.getByRole("button", { name: "Show the Overview" }).hover();
		await expect(page.getByText("Show the Overview · ]", { exact: true })).toBeVisible();
		await page.screenshot({ path: screenshotPath("605-show-in-header.png") });
		await expect(header.getByRole("button", { name: "Hide threads" })).toHaveCount(0);
		await expect(header.getByText(/^(Hide|Show) threads$/)).toHaveCount(0);
	});

	test("hide is there while the Overview is loading and after it failed, at 1440px (#605)", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		let release: () => void = () => {};
		const held = new Promise<void>((resolve) => {
			release = resolve;
		});
		await page.route(
			(url) => url.pathname === "/v1/threads/msg_root/overview",
			async (route) => {
				await held;
				await route.fulfill({
					status: 500,
					contentType: "application/problem+json",
					body: '{"status":500,"code":"internal","title":"boom","type":"about:blank"}',
				});
			},
		);
		await page.goto("/channels/dev/threads/msg_root");
		await expect(panel(page).getByRole("status")).toBeVisible();
		await expect(toggle(page, "Hide the Overview")).toHaveCount(1);
		await page.screenshot({ path: screenshotPath("605-hide-loading.png") });
		release();
		await expect(panel(page).getByRole("alert")).toBeVisible();
		await expect(toggle(page, "Hide the Overview")).toHaveCount(1);
		await page.screenshot({ path: screenshotPath("605-hide-failed.png") });
		await toggle(page, "Hide the Overview").click();
		await expect(panel(page)).toBeHidden();
		await expect(toggle(page, "Show the Overview")).toBeVisible();
	});

	test("the sheet below xl closes with the icon while the Overview failed (#605)", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1024, height: 900 });
		await page.route(
			(url) => url.pathname === "/v1/threads/msg_root/overview",
			(route) =>
				route.fulfill({
					status: 500,
					contentType: "application/problem+json",
					body: '{"status":500,"code":"internal","title":"boom","type":"about:blank"}',
				}),
		);
		await page.goto("/channels/dev/threads/msg_root?panel=overview");
		await expect(panel(page).getByRole("alert")).toBeVisible();
		await toggle(page, "Hide the Overview").click();
		await expect(page).not.toHaveURL(/panel=/);
		await expect(panel(page)).toBeHidden();
	});

	test("at 1024px it opens the sheet and closes it, and ] does the same", async ({ page }) => {
		await page.setViewportSize({ width: 1024, height: 900 });
		await page.goto("/channels/dev/threads/msg_root");
		await expect(panel(page)).toBeHidden();

		await toggle(page, "Show the Overview").click();
		await expect(page).toHaveURL(/\?panel=overview$/);
		await expect(panel(page)).toBeVisible();
		await expect(toggle(page, "Hide the Overview")).toHaveAttribute("aria-expanded", "true");

		await page.keyboard.press("]");
		await expect(page).not.toHaveURL(/panel=/);
		await expect(panel(page)).toBeHidden();
		await page.keyboard.press("]");
		await expect(panel(page)).toBeVisible();
		await toggle(page, "Hide the Overview").click();
		await expect(panel(page)).toBeHidden();
	});

	test("at 390px it opens the sheet", async ({ page }) => {
		await page.setViewportSize({ width: 390, height: 844 });
		await page.goto("/channels/dev/threads/msg_root");
		const button = toggle(page, "Show the Overview");
		const box = await button.boundingBox();
		expect(box?.width ?? 0).toBeGreaterThanOrEqual(44);
		expect(box?.height ?? 0).toBeGreaterThanOrEqual(44);
		await button.click();
		await expect(page).toHaveURL(/\?panel=overview$/);
		await expect(page.getByRole("dialog", { name: "Overview" })).toBeVisible();
	});
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`the thread header with its icons in ${theme}`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await page.setViewportSize({ width: 1440, height: 900 });
		await page.goto("/channels/dev/threads/msg_root");
		await expect(panel(page)).toBeVisible();
		await page.screenshot({ path: screenshotPath(`546-thread-icons-${theme}.png`) });
		const unnamed = await pane(page)
			.getByRole("button")
			.evaluateAll(
				(buttons) =>
					buttons.filter((b) => !b.getAttribute("aria-label") && !(b.textContent ?? "").trim())
						.length,
			);
		expect(unnamed).toBe(0);
	});
}

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`the Overview's own hide icon, and the header's show icon once hidden, in ${theme} (#605)`, async ({
		page,
	}) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await page.setViewportSize({ width: 1440, height: 900 });
		await page.goto("/channels/dev/threads/msg_root");
		await expect(panel(page).getByRole("button", { name: "Hide the Overview" })).toBeVisible();
		await page.screenshot({ path: screenshotPath(`605-overview-hide-${theme}.png`) });
		await panel(page).getByRole("button", { name: "Hide the Overview" }).click();
		await expect(pane(page).getByRole("button", { name: "Show the Overview" })).toBeVisible();
		await page.screenshot({ path: screenshotPath(`605-header-show-${theme}.png`) });
	});
}
