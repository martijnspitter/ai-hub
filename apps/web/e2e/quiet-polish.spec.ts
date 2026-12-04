// Quiet polish from the D1 review (#228): toasts never cover what you type into, a thread reads like a document,
// system high contrast follows the OS, and at most three toasts show at once.
import { mkdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { expect, type Page, test } from "@playwright/test";
import {
	annasAgent,
	bob,
	channel,
	message,
	messagePosted,
	mockChannels,
	mockChannelThreads,
	mockEventStream,
	mockLiveEventStream,
	mockPost,
	mockServerInfo,
	mockSession,
	mockThread,
	mockThreadSessions,
	thread,
} from "./hub-mocks";

const docs = join(dirname(fileURLToPath(import.meta.url)), "..", "..", "..", "docs", "screenshots");

const dev = channel("dev", "Building the hub with the hub");
const root = message("msg_root", "msg_root", annasAgent, "A short plan.", "2026-12-01T10:05:00Z");
const reply = message("msg_reply", "msg_root", bob, "Fine.", "2026-12-01T10:30:00Z");

const pane = (page: Page) => page.getByRole("region", { name: "Thread" });

async function openThread(page: Page, { notice = false } = {}) {
	// An unreachable hub raises a toast while the composer is on screen.
	await mockServerInfo(page, ...(notice ? (["unreachable"] as const) : []));
	await mockSession(page);
	await mockEventStream(page);
	await mockThreadSessions(page, []);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 1, reply.created_at)]);
	await mockThread(page, thread(root, 1, reply.created_at), [root, reply]);
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/channels/dev/threads/msg_root");
	await expect(pane(page).getByRole("article")).toHaveCount(2);
}

test("a short thread is top-aligned and the composer stays at the bottom", async ({ page }) => {
	await openThread(page);
	const header = await pane(page).locator("header").first().boundingBox();
	const first = await pane(page).getByRole("article").first().boundingBox();
	const composer = await pane(page)
		.getByRole("combobox", { name: "Reply in thread" })
		.boundingBox();
	const region = await pane(page).boundingBox();
	if (!header || !first || !composer || !region) throw new Error("not laid out");
	// The first message sits right under the header, not at the bottom of an empty pane.
	expect(first.y - (header.y + header.height)).toBeLessThan(60);
	expect(composer.y + composer.height).toBeGreaterThan(region.y + region.height - 60);
});

// A long thread keeps its newest message in view (#228 review): it opens at the end, follows what arrives while you
// are at the bottom, leaves you alone (with a "New messages" button) while you read above, and your own send scrolls.
const longThread = Array.from({ length: 40 }, (_, i) =>
	message(
		i === 0 ? "msg_root" : `msg_long_${i}`,
		"msg_root",
		i % 2 ? bob : annasAgent,
		`Long message ${i}.\n\nWith a second paragraph so it takes room.`,
		`2026-12-01T10:${String(i).padStart(2, "0")}:00Z`,
	),
);
const longRoot = longThread[0] as (typeof longThread)[number];

async function openLongThread(page: Page) {
	const stream = await mockLiveEventStream(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockThreadSessions(page, []);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(longRoot, 39, "2026-12-01T10:39:00Z")]);
	await mockThread(page, thread(longRoot, 39, "2026-12-01T10:39:00Z"), longThread);
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/channels/dev/threads/msg_root");
	return stream;
}

const live = (seq: number, text: string) =>
	messagePosted(
		seq,
		message(
			`msg_live_${seq}`,
			"msg_root",
			bob,
			text,
			`2026-12-01T11:${String(seq).padStart(2, "0")}:00Z`,
		),
	);

const scrollUp = (page: Page) =>
	pane(page)
		.getByRole("list", { name: "Messages" })
		.evaluate((list) => {
			// The scroll container is the list's scrollable ancestor.
			let element = list.parentElement;
			while (element && getComputedStyle(element).overflowY !== "auto") {
				element = element.parentElement;
			}
			if (element) element.scrollTop = 0;
		});

test("a long thread opens at its newest message", async ({ page }) => {
	await openLongThread(page);
	const articles = pane(page).getByRole("article");
	await expect(articles).toHaveCount(40);
	await expect(articles.last()).toBeInViewport();
	await expect(articles.first()).not.toBeInViewport();
});

test("a message arriving while you are at the bottom is followed", async ({ page }) => {
	const stream = await openLongThread(page);
	const articles = pane(page).getByRole("article");
	await expect(articles.last()).toBeInViewport();
	stream.publish(live(1, "Fresh from Bob."));
	await expect(articles).toHaveCount(41);
	await expect(articles.last()).toContainText("Fresh from Bob.");
	await expect(articles.last()).toBeInViewport();
	await expect(pane(page).getByRole("button", { name: "New messages" })).toHaveCount(0);
});

test("while you read above, a new message isn't followed and New messages brings you down", async ({
	page,
}) => {
	const stream = await openLongThread(page);
	const articles = pane(page).getByRole("article");
	await expect(articles.last()).toBeInViewport();
	await scrollUp(page);
	await expect(articles.first()).toBeInViewport();
	stream.publish(live(1, "Fresh from Bob."));
	await expect(articles).toHaveCount(41);
	await expect(articles.last()).not.toBeInViewport();
	await expect(articles.first()).toBeInViewport();
	const jump = pane(page).getByRole("button", { name: "New messages" });
	await expect(jump).toBeVisible();
	await jump.focus();
	await page.keyboard.press("Enter");
	await expect(articles.last()).toBeInViewport();
	await expect(jump).toHaveCount(0);
});

test("sending a reply scrolls to it, even from above", async ({ page }) => {
	await openLongThread(page);
	await mockPost(page, "/v1/threads/msg_root/replies", ({ body }) =>
		message("msg_mine", "msg_root", annasAgent, body, "2026-12-01T12:00:00Z"),
	);
	const articles = pane(page).getByRole("article");
	await expect(articles.last()).toBeInViewport();
	await scrollUp(page);
	await expect(articles.first()).toBeInViewport();
	const composer = pane(page).getByRole("combobox", { name: "Reply in thread" });
	await composer.fill("My own reply.");
	await composer.press("Enter");
	const mine = pane(page).getByRole("article").filter({ hasText: "My own reply." });
	await expect(mine).toBeInViewport();
});

test("toasts sit at the top right and never cover the composer", async ({ page }) => {
	await openThread(page, { notice: true });
	const composer = pane(page).getByRole("combobox", { name: "Reply in thread" });
	const toast = page.getByRole("list", { name: "Notices" }).getByRole("alert").first();
	await expect(toast).toBeVisible();
	const toastBox = await toast.boundingBox();
	const composerBox = await composer.boundingBox();
	const send = await pane(page).getByRole("button", { name: "Send" }).boundingBox();
	if (!toastBox || !composerBox || !send) throw new Error("not laid out");
	const overlaps = (a: typeof toastBox, b: typeof toastBox) =>
		a.x < b.x + b.width && b.x < a.x + a.width && a.y < b.y + b.height && b.y < a.y + a.height;
	expect(overlaps(toastBox, composerBox)).toBe(false);
	expect(overlaps(toastBox, send)).toBe(false);
	if (process.env.DESIGN_SCREENSHOTS) {
		mkdirSync(docs, { recursive: true });
		await page.screenshot({ path: join(docs, "228-thread-toast.png") });
	}
	expect(toastBox.y).toBeLessThan(120);
	expect(toastBox.x + toastBox.width).toBeGreaterThan(1440 - 40);
});

test("system theme follows prefers-contrast: more; a chosen theme wins", async ({ page }) => {
	await mockSession(page);
	await mockServerInfo(page);
	await mockEventStream(page);
	const canvas = () => page.evaluate(() => getComputedStyle(document.body).backgroundColor);
	await page.emulateMedia({ colorScheme: "light", contrast: "no-preference" });
	await page.goto("/");
	await expect(page.getByRole("heading", { level: 1, name: "Work in progress" })).toBeVisible();
	const normal = await canvas();

	await page.emulateMedia({ colorScheme: "light", contrast: "more" });
	await expect.poll(canvas).not.toBe(normal);
	// High contrast is the darkest canvas: pure black.
	await expect.poll(canvas).toMatch(/^(rgb\(0, 0, 0\)|oklch\(0 0 262\)|color\(srgb 0 0 0\))/);

	await page
		.getByRole("radiogroup", { name: "Theme" })
		.getByRole("radio", { name: "Light" })
		.click();
	await expect.poll(canvas).toBe(normal);
});
