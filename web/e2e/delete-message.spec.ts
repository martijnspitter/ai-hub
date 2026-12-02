// Deleting messages (#99): a deleted message shows live as its tombstone, who deleted it, never what it said.
import { expect, test } from "@playwright/test";
import {
	anna,
	annasAgent,
	bob,
	channel,
	message,
	messageDeleted,
	messagePosted,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockUsers,
	thread,
	user,
} from "./hub-mocks";

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockUsers(page, [user(anna), user(bob)]);
});

test("a message deleted while you look at it turns into its tombstone", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	const dev = channel("dev");
	const kept = message("msg_kept", "msg_kept", bob, "Standup at ten.", "2026-12-01T10:00:00Z");
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(kept, 0, kept.created_at)]);

	await page.goto("/channels/dev");
	const chat = page.getByRole("list", { name: "Messages" }).first();
	await expect(chat.getByRole("article")).toHaveCount(1);

	const oops = message(
		"msg_oops",
		"msg_oops",
		annasAgent,
		"Posted in the wrong channel.",
		"2026-12-01T10:05:00Z",
	);
	stream.publish(messagePosted(1, oops));
	await expect(chat.getByRole("article")).toContainText([
		"Standup at ten.",
		"Posted in the wrong channel.",
	]);

	stream.publish(messageDeleted(2, oops, annasAgent, "2026-12-01T10:06:00Z"));
	const tombstone = chat.getByRole("article").last();
	await expect(tombstone).toContainText("Message deleted by Anna's agent · on behalf of Anna");
	await expect(chat).not.toContainText("Posted in the wrong channel.");
	await expect(chat.getByRole("article").first()).toContainText("Standup at ten.");
});
