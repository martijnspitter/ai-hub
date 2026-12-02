// Cards in messages (#86, ADR-0026): a facts@1 card draws as labelled values below the body, from a snapshot and
// live; a card type this client doesn't know shows the body only.
import { expect, type Page, test } from "@playwright/test";
import type { components } from "../src/shared/api/schema.gen";
import {
	annasAgent,
	channel,
	message,
	messagePosted,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	thread,
} from "./hub-mocks";

type Card = components["schemas"]["Card"];

const dev = channel("dev");

const prFacts: Card = {
	type: "facts",
	version: 1,
	data: {
		title: "Pull request",
		rows: [
			{ label: "PR", value: "#42 agent CLI", link: "https://github.com/acme/web-app/pull/42" },
			{ label: "Checks", value: "all green" },
		],
	},
	text: "Pull request\n  PR      #42 agent CLI (https://github.com/acme/web-app/pull/42)\n  Checks  all green",
};

const futureCard = {
	type: "progress",
	version: 1,
	data: { state: "running" },
	text: "Progress: running",
} as unknown as Card;

const chat = (page: Page) => page.getByRole("list", { name: "Messages" }).first();

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
});

test("a facts card draws as labelled values below the body; an unknown card type shows the body only", async ({
	page,
}) => {
	await mockLiveEventStream(page);
	const withFacts = {
		...message("msg_1", "msg_1", annasAgent, "PR is up for #13: green.", "2026-12-01T10:01:00Z"),
		cards: [prFacts],
	};
	const withFuture = {
		...message("msg_2", "msg_2", annasAgent, "Deploy started.", "2026-12-01T10:02:00Z"),
		cards: [futureCard],
	};
	await mockChannelThreads(page, dev, [
		thread(withFuture, 0, withFuture.created_at),
		thread(withFacts, 0, withFacts.created_at),
	]);
	await page.goto("/channels/dev");

	const messages = chat(page).getByRole("article");
	const card = messages.nth(0).getByRole("region", { name: "Facts" });
	await expect(card).toContainText("Pull request");
	await expect(card.getByRole("term")).toHaveText(["PR", "Checks"]);
	await expect(card.getByRole("definition")).toHaveText(["#42 agent CLI", "all green"]);
	await expect(card.getByRole("link", { name: "#42 agent CLI" })).toHaveAttribute(
		"href",
		"https://github.com/acme/web-app/pull/42",
	);

	await expect(messages.nth(1)).toContainText("Deploy started.");
	await expect(messages.nth(1).locator("[data-card]")).toHaveCount(0);
	await expect(messages.nth(1)).not.toContainText("running");
});

test("a card that arrives live draws too", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	const root = message("msg_1", "msg_1", annasAgent, "Starting on #13.", "2026-12-01T10:01:00Z");
	await mockChannelThreads(page, dev, [thread(root, 0, root.created_at)]);
	await page.goto("/channels/dev");
	await expect(chat(page)).toContainText("Starting on #13.");

	const update = {
		...message("msg_2", "msg_2", annasAgent, "PR is up.", "2026-12-01T10:02:00Z"),
		cards: [prFacts],
	};
	stream.publish(messagePosted(1, update));
	await expect(chat(page).getByRole("region", { name: "Facts" })).toContainText("all green");
});
