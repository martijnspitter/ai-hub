// Asks in the inbox (#12): a wake-up approval and a choice, answered with buttons.
import { expect, test } from "@playwright/test";
import type { components } from "../src/shared/api/schema.gen";
import {
	anna,
	annasAgent,
	bob,
	channel,
	hubEvent,
	inboxEvent,
	message,
	mockAnswerAsk,
	mockChannels,
	mockInbox,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
} from "./hub-mocks";

type InboxItem = components["schemas"]["InboxItem"];
type Ask = components["schemas"]["Ask"];

const question = {
	...message(
		"msg_wake",
		"msg_wake",
		annasAgent,
		"May I wake up to work on it in work mode (may change code)? Bob (@bob) wrote to me in thread msg_bob.",
		"2026-12-01T10:31:00Z",
	),
	channel_id: "spc_unit",
};
const wakeAsk: Ask = {
	id: "ask_wake",
	kind: "wake",
	state: "open",
	question: question.body,
	options: ["approve", "approve_talk", "deny"],
	asked_by: annasAgent,
	asked_for: [anna],
	message_id: question.id,
	thread_id: question.thread_id,
	channel_id: question.channel_id,
	expires_at: "2026-12-02T10:31:00Z",
	answer: null,
	answered_at: null,
	wake: {
		agent: annasAgent,
		mode: "work",
		item_id: "inb_bob",
		thread_id: "msg_bob",
		trigger_author: bob,
	},
	created_at: question.created_at,
};
const askItem = (id: string, ask: Ask, msg: typeof question): InboxItem => ({
	id,
	kind: "ask",
	state: "pending",
	recipient: anna,
	message_id: msg.id,
	thread_id: msg.thread_id,
	channel_id: msg.channel_id,
	message: msg,
	ask,
	created_at: msg.created_at,
	updated_at: msg.created_at,
});

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [channel("dev")]);
});

test("approve a wake-up from the inbox", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockInbox(page, [askItem("inb_wake", wakeAsk, question)]);
	const answers = await mockAnswerAsk(page);

	await page.clock.install();
	await page.goto("/inbox");
	const entry = page.getByRole("list", { name: "Inbox" }).getByRole("listitem");
	await expect(entry).toContainText("Wake-up approval");
	await expect(entry).toContainText("Anna's agent");
	const buttons = entry.getByRole("group", { name: "Answer" }).getByRole("button");
	await expect(buttons).toHaveText(["Approve", "Approve as talk-only", "Deny"]);

	await buttons.filter({ hasText: "Approve as talk-only" }).click();
	await page.clock.runFor(5000); // past the undo window
	await expect.poll(() => answers.length).toBe(1);
	expect(new URL(answers[0]?.url() ?? "").pathname).toBe("/v1/asks/ask_wake/answer");
	expect(answers[0]?.postDataJSON()).toEqual({ answer: "approve_talk" });
	await expect(page.getByText("Inbox zero: nothing needs you.")).toBeVisible();
});

test("an ask that arrives live shows its options, and closes when someone answers it", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await mockInbox(page, []);

	await page.goto("/inbox");
	await expect(page.getByText("Inbox zero: nothing needs you.")).toBeVisible();
	stream.publish(
		hubEvent(1, "ask.created", "ask:ask_db", {
			ask_id: "ask_db",
			kind: "choice",
			question: "Postgres or SQLite?",
			options: ["Postgres", "SQLite"],
			asked_by: bob.id,
			asked_for: [anna.id],
			message_id: "msg_db",
			thread_id: "msg_db",
			space_id: "spc_dev",
		}),
		inboxEvent(2, "inbox.item_created", {
			item_id: "inb_db",
			recipient_id: anna.id,
			kind: "ask",
			message_id: "msg_db",
			thread_id: "msg_db",
			space_id: "spc_dev",
		}),
	);
	const entry = page.getByRole("list", { name: "Inbox" }).getByRole("listitem");
	await expect(entry).toContainText("Ask");
	await expect(entry.getByRole("group", { name: "Answer" }).getByRole("button")).toHaveText([
		"Postgres",
		"SQLite",
	]);

	// Carol answered first: the ask closes, and so does Anna's item.
	stream.publish(
		hubEvent(3, "ask.answered", "ask:ask_db", {
			ask_id: "ask_db",
			message_id: "msg_db",
			answer: "SQLite",
			answered_by: "usr_carol",
		}),
		inboxEvent(4, "inbox.item_done", { item_id: "inb_db", recipient_id: anna.id }),
	);
	await expect(page.getByText("Inbox zero: nothing needs you.")).toBeVisible();
});

test("an irreversible ask asks to confirm Approve in the inbox too (#90)", async ({ page }) => {
	await mockLiveEventStream(page);
	const deploy: Ask = {
		...wakeAsk,
		id: "ask_deploy",
		kind: "approve",
		options: ["approve", "deny"],
		irreversible: true,
	};
	await mockInbox(page, [askItem("inb_deploy", deploy, question)]);
	const answers = await mockAnswerAsk(page);

	await page.goto("/inbox");
	const entry = page.getByRole("list", { name: "Inbox" }).getByRole("listitem");
	await entry.getByRole("button", { name: "Approve" }).click();
	const confirm = entry.getByRole("alertdialog");
	await expect(confirm).toContainText("“Approve” can't be undone. Answer it?");
	expect(answers).toHaveLength(0);
	await confirm.getByRole("button", { name: "Yes, answer" }).click();
	await expect.poll(() => answers.length).toBe(1);
	expect(answers[0]?.postDataJSON()).toEqual({ answer: "approve" });
});
