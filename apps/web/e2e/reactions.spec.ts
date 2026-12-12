// Reactions in the web app (#359, web part of #300): `r` or the React button on a message opens the picker, the row
// under the message counts them (yours is pressed, who reacted shows on hover and focus), and clicking yours takes it
// back. The page predicts nothing: the row changes when `reaction.added` / `reaction.removed` arrive.
import { expect, test } from "./fixtures";
import {
	annasAgent,
	bob,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	mockThreadActivity,
	mockThreadSessions,
	mockWorkStatus,
	reactionChanged,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const dev = channel("dev", "Building the hub with the hub");
const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"Starting on #13.",
	"2026-12-01T10:05:00Z",
);
const reply = message("msg_reply", "msg_root", bob, "Looks good to me.", "2026-12-01T10:10:00Z");
const open = thread(root, 1, reply.created_at);

const panel = (page: import("@playwright/test").Page) =>
	page.getByRole("region", { name: "Thread" });

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockWorkStatus(page, () => []);
	await mockThreadSessions(page, []);
	await mockThreadActivity(page, "msg_root");
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [open]);
	await mockThread(page, open, [root, reply]);
});

test("r opens the picker on the message under the pointer, the row counts, clicking yours takes it back", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	const calls: string[] = [];
	await page.route(
		(url) => url.pathname.startsWith("/v1/messages/msg_reply/reactions"),
		(route) => {
			const request = route.request();
			const emoji = decodeURIComponent(new URL(request.url()).pathname.split("/").pop() ?? "");
			calls.push(
				request.method() === "POST"
					? `POST ${request.postDataJSON().emoji} ${request.headers()["idempotency-key"] ? "keyed" : "unkeyed"}`
					: `DELETE ${emoji}`,
			);
			return route.fulfill({ json: reply });
		},
	);

	await page.goto("/channels/dev/threads/msg_root");
	const bobs = panel(page).getByRole("article", { name: /Bob/ });
	await expect(bobs).toBeVisible();
	await expect(panel(page).getByRole("list", { name: "Reactions" })).toHaveCount(0);

	// `r` reacts to the message the pointer is on: the picker opens there with focus in it.
	await bobs.hover();
	await page.keyboard.press("r");
	const picker = bobs.getByRole("toolbar", { name: "Choose a reaction" });
	await expect(picker.getByRole("button")).toHaveCount(6);
	await expect(picker.getByRole("button", { name: "👍 ok" })).toBeFocused();
	await page.screenshot({ path: screenshotPath("359-reaction-picker.png") });
	await picker.getByRole("button", { name: "👀 seen" }).click();
	await expect.poll(() => calls).toEqual(["POST 👀 keyed"]);
	await expect(picker).toHaveCount(0);
	// Nothing is predicted: the row appears with the event.
	await expect(bobs.getByRole("list", { name: "Reactions" })).toHaveCount(0);
	stream.publish(reactionChanged(1, "reaction.added", reply, "👀"));
	const row = bobs.getByRole("list", { name: "Reactions" });
	await expect(row.getByRole("button")).toHaveText(["👀1"]);
	await expect(row.getByRole("button", { name: "👀 1: You" })).toHaveAttribute(
		"aria-pressed",
		"true",
	);

	// Someone else's reaction counts too; theirs isn't yours.
	stream.publish(
		reactionChanged(2, "reaction.added", reply, "👀", bob),
		reactionChanged(3, "reaction.added", reply, "❓", bob),
	);
	await expect(row.getByRole("button", { name: "👀 2: You, Bob" })).toBeVisible();
	await expect(row.getByRole("button", { name: "❓ 1: Bob" })).toHaveAttribute(
		"aria-pressed",
		"false",
	);

	// Who reacted shows on hover and on focus.
	await row.getByRole("button", { name: /^👀/ }).hover();
	await expect(page.getByText("You, Bob reacted with 👀")).toBeVisible();
	await page.mouse.move(0, 0);
	await row.getByRole("button", { name: /^👀/ }).focus();
	await page.keyboard.press("Tab");
	await expect(page.getByText("Bob reacted with ❓")).toBeVisible();
	for (const theme of ["light", "dark", "high-contrast"]) {
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await page.screenshot({ path: screenshotPath(`359-reactions-${theme}.png`) });
	}

	// Clicking yours takes it back; the count drops with the event.
	await row.getByRole("button", { name: "👀 2: You, Bob" }).click();
	await expect.poll(() => calls).toEqual(["POST 👀 keyed", "DELETE 👀"]);
	stream.publish(reactionChanged(4, "reaction.removed", reply, "👀"));
	await expect(row.getByRole("button", { name: "👀 1: Bob" })).toBeVisible();
	// Clicking an emoji you haven't reacted with adds yours.
	await row.getByRole("button", { name: "❓ 1: Bob" }).click();
	await expect.poll(() => calls.at(-1)).toBe("POST ❓ keyed");
});

test("the React button opens the picker and Esc closes it without leaving the thread or a picker to close", async ({
	page,
}) => {
	await mockLiveEventStream(page);
	await page.goto("/channels/dev/threads/msg_root");
	const first = panel(page).getByRole("article").first();
	await first.hover();
	await first.getByRole("button", { name: "React" }).click();
	await expect(first.getByRole("toolbar", { name: "Choose a reaction" })).toBeVisible();
	await page.keyboard.press("Escape");
	await expect(first.getByRole("toolbar", { name: "Choose a reaction" })).toHaveCount(0);
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_root$/);
	// Closed, there is no picker to close: the command centre doesn't offer it (#681).
	await page.keyboard.press("Control+k");
	const centre = page.getByRole("dialog", { name: "Command centre" });
	await expect(centre.getByRole("option", { name: /Mute or unmute the thread/ })).toBeVisible();
	await expect(centre.getByRole("option", { name: /Close the reaction picker/ })).toHaveCount(0);
});

test("the add button sits at the end of the row below the message and shows on hover, focus and with reactions (#398)", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await page.goto("/channels/dev/threads/msg_root");
	const bobs = panel(page).getByRole("article", { name: /Bob/ });
	const add = bobs.getByRole("button", { name: "React" });
	const control = add.locator("xpath=..");
	await expect(control).toHaveCSS("opacity", "0");
	await bobs.hover();
	await expect(control).toHaveCSS("opacity", "1");
	// Below the message body, not in its top-right corner.
	const body = await bobs.getByText("Looks good to me.").boundingBox();
	const button = await add.boundingBox();
	expect(button?.y).toBeGreaterThan((body?.y ?? 0) + (body?.height ?? 0) - 1);
	await page.mouse.move(0, 0);
	await expect(control).toHaveCSS("opacity", "0");
	await add.focus();
	await expect(control).toHaveCSS("opacity", "1");

	// With reactions the button stays, after the chips in the same row.
	stream.publish(reactionChanged(1, "reaction.added", reply, "👀", bob));
	const chip = bobs.getByRole("button", { name: /^👀/ });
	await page.mouse.move(0, 0);
	await expect(control).toHaveCSS("opacity", "1");
	const chipBox = await chip.boundingBox();
	const addBox = await add.boundingBox();
	expect(addBox?.y).toBeLessThan((chipBox?.y ?? 0) + (chipBox?.height ?? 0));
	expect(addBox?.x).toBeGreaterThan((chipBox?.x ?? 0) + (chipBox?.width ?? 0) - 1);

	// The picker opens at the button, below the message.
	await add.click();
	const picker = bobs.getByRole("toolbar", { name: "Choose a reaction" });
	await expect(picker).toBeVisible();
	const pickerBox = await picker.boundingBox();
	expect(pickerBox?.y).toBeGreaterThan((body?.y ?? 0) + (body?.height ?? 0) - 1);
});

test.describe("touch screen", () => {
	test.use({ hasTouch: true, isMobile: true, viewport: { width: 390, height: 800 } });

	test("the add button is always there and opens the picker by tap (#398)", async ({ page }) => {
		await mockLiveEventStream(page);
		await page.goto("/channels/dev/threads/msg_root");
		const bobs = panel(page).getByRole("article", { name: /Bob/ });
		const add = bobs.getByRole("button", { name: "React" });
		await expect(add.locator("xpath=..")).toHaveCSS("opacity", "1");
		await add.tap();
		await expect(bobs.getByRole("toolbar", { name: "Choose a reaction" })).toBeVisible();
		await page.screenshot({ path: screenshotPath("398-reactions-touch.png") });
	});
});
