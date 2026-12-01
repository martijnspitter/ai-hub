// Live server changes arrive through the event stream: SSE adapter → eventsReceived(batch) → channels event reducer.
import { expect, test } from "@playwright/test";
import {
	channelCreated,
	hubEvent,
	mockEventStream,
	mockServerInfo,
	mockSession,
} from "./hub-mocks";

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
});

test("channels created on the event stream appear in the list, sorted", async ({ page }) => {
	await mockEventStream(page, [
		channelCreated(1, "web-app", "The acme/web-app repository"),
		hubEvent(2, "message.posted", "thread:msg_1", { message_id: "msg_1", body: "Hello" }),
		channelCreated(3, "dev"),
	]);

	await page.goto("/channels");

	const list = page.getByRole("list", { name: "Channels" });
	await expect(list.getByRole("listitem")).toHaveText([
		"#dev",
		"#web-appThe acme/web-app repository",
	]);
});

test("the stream connects and reports its status", async ({ page }) => {
	const streamRequest = page.waitForRequest("**/v1/events*");
	await mockEventStream(page);

	await page.goto("/channels");

	expect(new URL((await streamRequest).url()).pathname).toBe("/v1/events");
	await expect(page.getByText("No channels yet.", { exact: false })).toBeVisible();
	// The mocked response ends, so the browser goes on to retry.
	await expect(page.getByRole("status", { name: "Live updates" })).toHaveText("Reconnecting…");
});
