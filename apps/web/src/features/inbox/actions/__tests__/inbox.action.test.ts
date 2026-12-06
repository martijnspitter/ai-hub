import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { AnswerAskCommand } from "../../commands/answer-ask.command";
import { ChangeAskConfirmationCommand } from "../../commands/change-ask-confirmation.command";
import { CompleteInboxItemCommand } from "../../commands/complete-inbox-item.command";
import { MarkThreadReadCommand } from "../../commands/mark-thread-read.command";
import { QueueAnswerAskCommand } from "../../commands/queue-answer-ask.command";
import { SendAnswerAskNowCommand } from "../../commands/send-answer-ask-now.command";
import { UndoAnswerAskCommand } from "../../commands/undo-answer-ask.command";
import { askActions } from "../ask.action";
import { inboxActions } from "../inbox.action";

const find = <T extends { id: string }>(list: readonly T[], id: string): T => {
	const found = list.find((action) => action.id === id);
	if (!found) {
		throw new Error(id);
	}
	return found;
};

describe("inbox actions", () => {
	it("open goes to the focused item's thread, done marks it done", () => {
		const context = contextOf({ itemId: "inb_1", path: "/channels/dev/threads/msg_1" });

		expect(find(inboxActions, "inbox.open").command(context)).toEqual(
			NavigateCommand({ path: "/channels/dev/threads/msg_1" }),
		);
		expect(find(inboxActions, "inbox.done").command(context)).toEqual(
			CompleteInboxItemCommand({ itemId: "inb_1" }),
		);
	});

	it("create nothing while no item has focus", () => {
		expect(find(inboxActions, "inbox.open").command(emptyActionContext)).toBeNull();
		expect(find(inboxActions, "inbox.done").command(emptyActionContext)).toBeNull();
	});
});

describe("thread.markRead", () => {
	const markRead = find(inboxActions, "thread.markRead");

	it("marks a thread read up to the seq the thread has seen", () => {
		expect(markRead.command(contextOf({ threadId: "msg_1", upToSeq: "42" }))).toEqual(
			MarkThreadReadCommand({ threadId: "msg_1", upToSeq: 42 }),
		);
	});

	it("creates nothing without a thread and a seq", () => {
		expect(markRead.command(emptyActionContext)).toBeNull();
		expect(markRead.command(contextOf({ threadId: "msg_1" }))).toBeNull();
	});
});

describe("ask.answer", () => {
	const answer = find(askActions, "ask.answer");

	it("queues an answer that can be undone, from an inbox item or from an approval card (#292)", () => {
		expect(
			answer.command(
				contextOf({ itemId: "inb_1", askId: "ask_1", answer: "deny", confirm: "false" }),
			),
		).toEqual(QueueAnswerAskCommand({ itemId: "inb_1", askId: "ask_1", answer: "deny" }));
		expect(
			answer.command(contextOf({ askId: "ask_1", answer: "approve", confirm: "false" })),
		).toEqual(QueueAnswerAskCommand({ itemId: null, askId: "ask_1", answer: "approve" }));
	});

	it("sends a confirmed answer at once", () => {
		expect(
			answer.command(
				contextOf({ askId: "ask_1", answer: "approve", confirm: "false", now: "true" }),
			),
		).toEqual(AnswerAskCommand({ itemId: null, askId: "ask_1", answer: "approve" }));
	});

	it("waits for the confirmation of an answer that can't be undone", () => {
		expect(
			answer.command(
				contextOf({ askId: "ask_1", answer: "approve", confirm: "true", scope: "s1" }),
			),
		).toEqual(
			ChangeAskConfirmationCommand({
				scope: "s1",
				confirmation: { itemId: null, askId: "ask_1", answer: "approve" },
			}),
		);
	});

	it("creates nothing without an ask and an answer", () => {
		expect(answer.command(emptyActionContext)).toBeNull();
	});
});

describe("ask.undo and ask.sendNow (#292)", () => {
	it("undo takes the ask the toast names, or the latest answer when none is named", () => {
		const undo = find(askActions, "ask.undo");

		expect(undo.command(contextOf({ undoAskId: "ask_1" }))).toEqual(
			UndoAnswerAskCommand({ askId: "ask_1" }),
		);
		expect(undo.command(emptyActionContext)).toEqual(UndoAnswerAskCommand({ askId: null }));
	});

	it("send now needs the ask", () => {
		const sendNow = find(askActions, "ask.sendNow");

		expect(sendNow.command(contextOf({ askId: "ask_1" }))).toEqual(
			SendAnswerAskNowCommand({ askId: "ask_1" }),
		);
		expect(sendNow.command(emptyActionContext)).toBeNull();
	});
});
