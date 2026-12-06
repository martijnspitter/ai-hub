// Approval cards (#90, ADR-0026): an ask shows as a card with buttons; an answer that can't be undone asks for a
// confirmation first; the hub updates the card in place once it is answered.
import { expect, test } from "@playwright/test";
import type { components } from "../src/shared/api/schema.gen";
import {
	anna,
	annasAgent,
	channel,
	message,
	messageCardUpdated,
	mockAnswerAsk,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	thread,
} from "./hub-mocks";

type Card = components["schemas"]["Card"];

const dev = channel("dev");

function approval(data: Record<string, unknown>): Card {
	return {
		type: "approval",
		version: 1,
		data: {
			ask_id: "ask_1",
			kind: "approve",
			state: "open",
			consequence: "Deploys v2 to production.",
			asked_by: {
				id: annasAgent.id,
				handle: annasAgent.handle,
				display_name: annasAgent.display_name,
			},
			asked_for: [{ id: anna.id, handle: anna.handle, display_name: anna.display_name }],
			options: [{ answer: "approve", confirm: true }, { answer: "deny" }],
			...data,
		},
		text: "Approval · open",
	} as Card;
}

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
});

test("Anna approves her agent's ask from its card, confirming first; the card then shows the decision", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	const answers = await mockAnswerAsk(page);
	const question = {
		...message("msg_ask", "msg_ask", annasAgent, "May I deploy?", "2026-12-01T10:01:00Z"),
		cards: [approval({})],
	};
	await mockChannelThreads(page, dev, [thread(question, 0, question.created_at)]);
	await page.goto("/channels/dev");

	const article = page.getByRole("list", { name: "Messages" }).first().getByRole("article").first();
	const card = article.getByRole("region", { name: "Approval" });
	await expect(card).toContainText("Waiting for an answer");
	await expect(card).toContainText("Anna's agent says: Deploys v2 to production.");
	const buttons = card.getByRole("group", { name: "Answer" }).getByRole("button");
	await expect(buttons).toHaveText(["Approve", "Deny"]);

	// Approve can't be undone: it asks first, and Cancel goes back without answering.
	await buttons.first().click();
	const confirm = card.getByRole("alertdialog");
	await expect(confirm).toContainText("“Approve” can't be undone. Answer it?");
	await confirm.getByRole("button", { name: "Cancel" }).click();
	await expect(confirm).toHaveCount(0);
	expect(answers).toHaveLength(0);

	await buttons.first().click();
	await card.getByRole("button", { name: "Yes, answer" }).click();
	await expect.poll(() => answers.length).toBe(1);
	expect(answers[0]?.url()).toContain("/v1/asks/ask_1/answer");
	expect(answers[0]?.postDataJSON()).toEqual({ answer: "approve" });

	stream.publish(
		messageCardUpdated(
			1,
			{
				...question,
				cards: [
					approval({
						state: "answered",
						answer: "approve",
						answered_by: { id: anna.id, handle: anna.handle, display_name: anna.display_name },
						answered_at: "2026-12-01T10:40:00Z",
					}),
				],
				version: 2,
			},
			anna,
			"2026-12-01T10:40:00Z",
		),
	);
	await expect(card).toContainText("Approved by Anna");
	await expect(card.getByRole("button")).toHaveCount(0);
	await expect(article).not.toContainText("edited");
});

test("someone the ask isn't for sees whom it waits for, and no buttons", async ({ page }) => {
	const other = {
		...message("msg_ask", "msg_ask", annasAgent, "May Bob deploy?", "2026-12-01T10:01:00Z"),
		cards: [
			approval({
				asked_for: [{ id: "usr_bob", handle: "bob", display_name: "Bob" }],
				expires_at: "2026-12-02T10:00:00Z",
			}),
		],
	};
	await mockChannelThreads(page, dev, [thread(other, 0, other.created_at)]);
	await page.goto("/channels/dev");
	const card = page.getByRole("region", { name: "Approval" }).first();
	await expect(card).toContainText("Waiting for Bob · expires");
	await expect(card.getByRole("button")).toHaveCount(0);
});

test("a wake ask's card offers approve for this thread (#156)", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	const answers = await mockAnswerAsk(page);
	const wake = approval({
		kind: "wake",
		consequence:
			"Anna's agent wakes up in talk mode (read-only) for Bob's message in thread msg_1.",
		options: [{ answer: "approve" }, { answer: "approve_thread" }, { answer: "deny" }],
	});
	const question = {
		...message("msg_ask", "msg_ask", annasAgent, "May I wake up?", "2026-12-01T10:01:00Z"),
		cards: [wake],
	};
	await mockChannelThreads(page, dev, [thread(question, 0, question.created_at)]);
	await page.clock.install();
	await page.goto("/channels/dev");

	const card = page.getByRole("region", { name: "Approval" }).first();
	const buttons = card.getByRole("group", { name: "Answer" }).getByRole("button");
	await expect(buttons).toHaveText(["Approve", "Approve for this thread", "Deny"]);
	await buttons.nth(1).click();
	await page.clock.runFor(5000); // past the undo window
	await expect.poll(() => answers.length).toBe(1);
	expect(answers[0]?.postDataJSON()).toEqual({ answer: "approve_thread" });

	stream.publish(
		messageCardUpdated(
			1,
			{
				...question,
				cards: [
					approval({
						...wake.data,
						state: "answered",
						answer: "approve_thread",
						answered_by: { id: anna.id, handle: anna.handle, display_name: anna.display_name },
						answered_at: "2026-12-01T10:40:00Z",
					}),
				],
				version: 2,
			},
			anna,
			"2026-12-01T10:40:00Z",
		),
	);
	await expect(card).toContainText("Approved for this thread by Anna");
});

test("a scope ask's card shows whose turn asked, and Anna grants it for this turn (ADR-0034)", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	const answers = await mockAnswerAsk(page);
	const scope = approval({
		kind: "choice",
		consequence:
			"Lets Anna's agent's session read thread msg_dm (“Private: the salary review.”): this turn only, or this thread for 24 hours. Triggered by Carol (@carol).",
		options: [{ answer: "this turn" }, { answer: "24 hours" }, { answer: "deny" }],
	});
	const question = {
		...message(
			"msg_scope",
			"msg_scope",
			annasAgent,
			"My session asks for a wider scope: read thread msg_dm.",
			"2026-12-01T10:01:00Z",
		),
		cards: [scope],
	};
	await mockChannelThreads(page, dev, [thread(question, 0, question.created_at)]);
	await page.clock.install();
	await page.goto("/channels/dev");

	const card = page.getByRole("region", { name: "Approval" }).first();
	await expect(card).toContainText("Waiting for an answer");
	await expect(card).toContainText("Triggered by Carol (@carol)");
	const buttons = card.getByRole("group", { name: "Answer" }).getByRole("button");
	await expect(buttons).toHaveText(["this turn", "24 hours", "deny"]);
	await buttons.first().click();
	await page.clock.runFor(5000); // past the undo window
	await expect.poll(() => answers.length).toBe(1);
	expect(answers[0]?.postDataJSON()).toEqual({ answer: "this turn" });

	stream.publish(
		messageCardUpdated(
			1,
			{
				...question,
				cards: [
					approval({
						...scope.data,
						state: "answered",
						answer: "this turn",
						answered_by: { id: anna.id, handle: anna.handle, display_name: anna.display_name },
						answered_at: "2026-12-01T10:40:00Z",
					}),
				],
				version: 2,
			},
			anna,
			"2026-12-01T10:40:00Z",
		),
	);
	await expect(card).toContainText("this turn");
	await expect(card).toContainText("Anna");
	await expect(card.getByRole("button")).toHaveCount(0);
});
