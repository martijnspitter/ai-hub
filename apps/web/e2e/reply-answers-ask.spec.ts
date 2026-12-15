// Replying to an ask in its thread answers it (#271): the composer says so before you send, one request carries
// `answers_ask_id`, and the marker leaves when the hub's events arrive. "Reply without answering" leaves the ask open.

import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	bob,
	channel,
	hubEvent,
	inboxEvent,
	message,
	messagePosted,
	mockChannels,
	mockChannelThreads,
	mockInbox,
	mockLiveEventStream,
	mockPost,
	mockServerInfo,
	mockSession,
	mockThread,
	starSpaces,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type InboxItem = components["schemas"]["InboxItem"];
type Ask = components["schemas"]["Ask"];

const dev = channel("dev");
const question = message("msg_q", "msg_q", bob, "@anna when do we ship?", "2026-12-01T10:05:00Z");
const textAsk: Ask = {
	id: "ask_text",
	kind: "text",
	state: "open",
	question: question.body,
	options: [],
	asked_by: bob,
	asked_for: [anna],
	message_id: question.id,
	thread_id: question.thread_id,
	channel_id: question.channel_id,
	expires_at: null,
	answer: null,
	answered_at: null,
	irreversible: false,
	created_at: question.created_at,
};
const choiceAsk: Ask = {
	...textAsk,
	id: "ask_choice",
	kind: "choice",
	options: ["Thursday", "Friday"],
};
const askItem = (ask: Ask): InboxItem => ({
	id: `inb_${ask.id}`,
	kind: "ask",
	state: "pending",
	recipient: anna,
	message_id: question.id,
	thread_id: question.thread_id,
	channel_id: question.channel_id,
	message: question,
	ask,
	created_at: question.created_at,
	updated_at: question.created_at,
});

const panel = (page: Page) => page.getByRole("region", { name: "Thread" });
const marker = (page: Page) =>
	page.getByRole("link", { name: /Inbox/ }).getByLabel("Items that need you");

async function open(page: Page, ask: Ask) {
	const stream = await mockLiveEventStream(page);
	await starSpaces(page, dev.id);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(question, 0, question.created_at)]);
	await mockThread(page, thread(question, 0, question.created_at), [question]);
	await mockInbox(page, [askItem(ask)]);
	const reply = message("msg_reply", "msg_q", anna, "Thursday.", "2026-12-01T10:10:00Z");
	const posts = await mockPost(page, "/v1/threads/msg_q/replies", ({ body }) => ({
		...reply,
		body,
	}));
	await page.goto("/channels/dev/threads/msg_q");
	return { stream, posts, reply };
}

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
});

test("replying to a text ask answers it: one request, one message, the marker goes", async ({
	page,
}) => {
	const { stream, posts, reply } = await open(page, textAsk);
	await expect(marker(page)).toHaveText("1");
	await expect(panel(page).getByText("Your reply answers Bob's question.")).toBeVisible();
	await page.screenshot({ path: screenshotPath("271-reply-answers-ask.png") });

	await panel(page).getByRole("combobox").fill("Thursday.");
	await panel(page).getByRole("button", { name: "Send", exact: true }).click();

	await expect.poll(() => posts.length).toBe(1);
	expect(posts[0]?.postDataJSON()).toEqual({ body: "Thursday.", answers_ask_id: "ask_text" });
	// The hub's one write: the message, the answer and the item done.
	stream.publish(
		messagePosted(1, reply),
		hubEvent(2, "ask.answered", "ask:ask_text", {
			ask_id: "ask_text",
			message_id: "msg_q",
			answer: "Thursday.",
			answered_by: anna.id,
		}),
		inboxEvent(3, "inbox.item_done", { item_id: "inb_ask_text", recipient_id: anna.id }),
	);
	await expect(marker(page)).toHaveCount(0);
	await expect(panel(page).getByRole("article")).toHaveText([/when do we ship/, /Thursday\./]);
	await expect(panel(page).getByText("Your reply answers")).toHaveCount(0);
});

test("reply without answering leaves the ask open", async ({ page }) => {
	const { posts } = await open(page, textAsk);
	await expect(panel(page).getByText("Your reply answers Bob's question.")).toBeVisible();

	await panel(page).getByRole("button", { name: "Reply without answering" }).click();
	await expect(panel(page).getByText("This reply won't answer Bob's question.")).toBeVisible();
	await panel(page).getByRole("combobox").fill("Not an answer yet.");
	await panel(page).getByRole("button", { name: "Send", exact: true }).click();

	await expect.poll(() => posts.length).toBe(1);
	expect(posts[0]?.postDataJSON()).toEqual({ body: "Not an answer yet." });
	await expect(marker(page)).toHaveText("1");
});

test("the keybinding switches answering off and on again", async ({ page }) => {
	await open(page, textAsk);
	const composer = panel(page).getByRole("combobox");
	await composer.focus();

	await page.keyboard.press("ControlOrMeta+Alt+a");
	await expect(panel(page).getByText("This reply won't answer Bob's question.")).toBeVisible();
	await page.keyboard.press("ControlOrMeta+Alt+a");
	await expect(panel(page).getByText("Your reply answers Bob's question.")).toBeVisible();
});

test("a choice ask isn't answered by a reply: the composer says nothing, the request names no ask", async ({
	page,
}) => {
	const { posts } = await open(page, choiceAsk);
	await expect(marker(page)).toHaveText("1");
	await expect(panel(page).getByText("Your reply answers")).toHaveCount(0);

	await panel(page).getByRole("combobox").fill("Let me think.");
	await panel(page).getByRole("button", { name: "Send", exact: true }).click();

	await expect.poll(() => posts.length).toBe(1);
	expect(posts[0]?.postDataJSON()).toEqual({ body: "Let me think." });
});
