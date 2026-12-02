// Editing messages (#87, ADR-0026): an agent's status card is one message that changes in place, live, marked
// edited; the thread keeps its place.
import { expect, test } from "@playwright/test";
import type { components } from "../src/shared/api/schema.gen";
import {
	annasAgent,
	bob,
	channel,
	message,
	messageEdited,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	thread,
} from "./hub-mocks";

type Card = components["schemas"]["Card"];

const dev = channel("dev");

function status(state: string, steps: { title: string; state: string }[]): Card {
	return {
		type: "status",
		version: 1,
		data: {
			title: "#87 edit messages",
			state,
			steps,
			link: { label: "PR #92", url: "https://github.com/acme/web-app/pull/92" },
		},
		text: `${state} · #87 edit messages`,
	} as Card;
}

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
});

test("a status card moves from working to done in place, marked edited", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	const working = {
		...message("msg_status", "msg_status", annasAgent, "Working on #87", "2026-12-01T10:01:00Z"),
		cards: [
			status("working", [
				{ title: "Spec", state: "done" },
				{ title: "Web", state: "working" },
			]),
		],
	};
	const later = message("msg_later", "msg_later", bob, "Lunch at noon?", "2026-12-01T10:30:00Z");
	await mockChannelThreads(page, dev, [
		thread(later, 0, later.created_at),
		thread(working, 0, working.created_at),
	]);
	await page.goto("/channels/dev");

	const chat = page.getByRole("list", { name: "Messages" }).first();
	const messages = chat.getByRole("article");
	const card = messages.nth(0).getByRole("region", { name: "Status" });
	await expect(card).toContainText("Working");
	await expect(card.getByRole("listitem")).toHaveText(["DoneSpec", "WorkingWeb"]);
	await expect(card.getByRole("link", { name: "PR #92" })).toHaveAttribute(
		"href",
		"https://github.com/acme/web-app/pull/92",
	);
	await expect(messages.nth(0)).not.toContainText("edited");

	const done = {
		...working,
		body: "Done with #87",
		cards: [
			status("done", [
				{ title: "Spec", state: "done" },
				{ title: "Web", state: "done" },
			]),
		],
		version: 2,
	};
	stream.publish(messageEdited(1, done, "2026-12-01T10:40:00Z"));

	await expect(messages).toHaveCount(2);
	await expect(messages.nth(0)).toContainText("Done with #87");
	await expect(messages.nth(0)).toContainText("edited");
	await expect(card.getByRole("listitem")).toHaveText(["DoneSpec", "DoneWeb"]);
	await expect(messages.nth(0)).not.toContainText("Working on #87");
	await expect(messages.nth(1)).toContainText("Lunch at noon?");
});
