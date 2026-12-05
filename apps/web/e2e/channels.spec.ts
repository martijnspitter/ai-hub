// Live server changes arrive through the event stream: SSE adapter → eventsReceived(batch) → channels event reducer.
import { expect, test } from "@playwright/test";
import {
	anna,
	bob,
	channelCreated,
	hubEvent,
	memberJoined,
	mockEventStream,
	mockServerInfo,
	mockSession,
} from "./hub-mocks";

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
});

test("channels you create or join on the event stream appear in the sidebar, sorted; others' stay in the picker", async ({
	page,
}) => {
	await mockEventStream(page, [
		channelCreated(1, "web-app", "The acme/web-app repository"),
		memberJoined(2, "web-app", anna),
		hubEvent(3, "message.posted", "thread:msg_1", { message_id: "msg_1", body: "Hello" }),
		channelCreated(4, "dev"),
		memberJoined(5, "dev", anna),
		channelCreated(6, "random", "Anything goes"),
		memberJoined(7, "random", bob),
	]);

	await page.goto("/");

	const nav = page.getByRole("navigation", { name: "Conversations" });
	await expect(nav.getByRole("link", { name: /^#/ })).toHaveText(["#dev", "#web-app"]);

	await nav.getByRole("button", { name: "Browse, join or create channels" }).click();
	const list = page.getByRole("list", { name: "Channels you can join" });
	await expect(list.getByRole("listitem")).toHaveText(["#randomAnything goes"]);
});

test("the stream connects and reports its status", async ({ page }) => {
	const streamRequest = page.waitForRequest("**/v1/events*");
	await mockEventStream(page);

	await page.goto("/");

	expect(new URL((await streamRequest).url()).pathname).toBe("/v1/events");
	// The mocked response ends, so the browser goes on to retry.
	await expect(page.getByRole("status", { name: "Live updates" })).toHaveText("Reconnecting…");
});
