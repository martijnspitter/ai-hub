// Live server changes arrive through the event stream: SSE adapter → eventsReceived(batch) → channels event reducer.
import { expect, test } from "./fixtures";
import {
	anna,
	bob,
	channel,
	channelCreated,
	hubEvent,
	memberJoined,
	messagePostedPayload,
	mockChannelThreads,
	mockEventStream,
	mockServerInfo,
	mockSession,
} from "./hub-mocks";

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	// #dev is in the sidebar, and a click on it reads its threads.
	await mockChannelThreads(page, channel("dev"), []);
});

test("channels you create or join on the event stream appear in the sidebar, sorted; others' are only in the channels view", async ({
	page,
}) => {
	await mockEventStream(page, [
		channelCreated(1, "web-app", "The acme/web-app repository"),
		memberJoined(2, "web-app", anna),
		hubEvent(
			3,
			"message.posted",
			"thread:msg_1",
			messagePostedPayload("msg_1", "msg_1", "spc_web-app"),
		),
		channelCreated(4, "dev"),
		memberJoined(5, "dev", anna),
		channelCreated(6, "random", "Anything goes"),
		memberJoined(7, "random", bob),
	]);

	await page.goto("/");

	const nav = page.getByRole("navigation", { name: "Conversations" });
	await expect(nav.getByRole("link", { name: /^#/ })).toHaveText(["#dev", "#web-app"]);

	await nav.getByRole("button", { name: "Browse, join or create channels" }).click();
	const rows = page
		.getByRole("dialog", { name: "Command centre" })
		.getByRole("listbox")
		.getByRole("option");
	await expect(rows).toHaveText([/#dev/, /#random\s*Anything goes · Not joined/, /#web-app/]);
});

test("the stream connects and reports its status", async ({ page }) => {
	const streamRequest = page.waitForRequest("**/v1/events*");
	await mockEventStream(page);

	await page.goto("/");

	expect(new URL((await streamRequest).url()).pathname).toBe("/v1/events");
	// The mocked response ends, so the browser goes on to retry.
	await expect(page.getByRole("status", { name: "Live updates" })).toHaveText("Reconnecting…");
});
