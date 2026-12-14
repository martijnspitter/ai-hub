import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { AnswerAskCommand } from "../../commands/answer-ask.command";
import { ChangeAskConfirmationCommand } from "../../commands/change-ask-confirmation.command";
import { ChangeAskNoteCommand } from "../../commands/change-ask-note.command";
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

	it("carries the trimmed note in the one command, queued, confirmed or sent at once (#406)", () => {
		const note = "Keep the old endpoint for a week.";
		expect(
			answer.command(
				contextOf({ askId: "ask_1", answer: "approve", confirm: "false", note: `  ${note}\n` }),
			),
		).toEqual(QueueAnswerAskCommand({ itemId: null, askId: "ask_1", answer: "approve", note }));
		expect(
			answer.command(
				contextOf({ askId: "ask_1", answer: "approve", confirm: "false", now: "true", note }),
			),
		).toEqual(AnswerAskCommand({ itemId: null, askId: "ask_1", answer: "approve", note }));
		expect(
			answer.command(
				contextOf({ askId: "ask_1", answer: "approve", confirm: "true", scope: "s1", note }),
			),
		).toEqual(
			ChangeAskConfirmationCommand({
				scope: "s1",
				confirmation: { itemId: null, askId: "ask_1", answer: "approve", note },
			}),
		);
	});

	it("sends no note field for a blank note", () => {
		expect(
			answer.command(contextOf({ askId: "ask_1", answer: "approve", confirm: "false", note: " " })),
		).toEqual(QueueAnswerAskCommand({ itemId: null, askId: "ask_1", answer: "approve" }));
	});
});

describe("ask.approve and ask.deny, the keys a and d", () => {
	const approve = find(askActions, "ask.approve");
	const deny = find(askActions, "ask.deny");
	const note = "Keep the old endpoint for a week.";

	it("carry the open note of the selected ask, as its buttons do (#734)", () => {
		const selected = { itemId: "inb_1", askId: "ask_1", scope: "s1", note: `  ${note}\n` };

		expect(approve.command(contextOf({ ...selected, approve: "answer" }))).toEqual(
			QueueAnswerAskCommand({ itemId: "inb_1", askId: "ask_1", answer: "approve", note }),
		);
		expect(approve.command(contextOf({ ...selected, approve: "confirm" }))).toEqual(
			ChangeAskConfirmationCommand({
				scope: "s1",
				confirmation: { itemId: "inb_1", askId: "ask_1", answer: "approve", note },
			}),
		);
		expect(deny.command(contextOf({ ...selected, deny: "answer" }))).toEqual(
			QueueAnswerAskCommand({ itemId: "inb_1", askId: "ask_1", answer: "deny", note }),
		);
	});

	it("send no note field without one", () => {
		expect(
			approve.command(contextOf({ itemId: "inb_1", askId: "ask_1", approve: "answer", note: " " })),
		).toEqual(QueueAnswerAskCommand({ itemId: "inb_1", askId: "ask_1", answer: "approve" }));
		expect(deny.command(contextOf({ itemId: "inb_1", askId: "ask_1", deny: "answer" }))).toEqual(
			QueueAnswerAskCommand({ itemId: "inb_1", askId: "ask_1", answer: "deny" }),
		);
	});

	it("create nothing where the ask doesn't take that answer", () => {
		expect(approve.command(contextOf({ askId: "ask_1", note }))).toBeNull();
		expect(deny.command(contextOf({ askId: "ask_1", note }))).toBeNull();
	});
});

describe("ask.note (#406)", () => {
	const note = find(askActions, "ask.note");

	it("opens the note field of the selected ask, bound to n", () => {
		expect(note.keybinding).toBe("n");
		expect(note.command(contextOf({ askId: "ask_1", canNote: "true" }))).toEqual(
			ChangeAskNoteCommand({ askId: "ask_1", change: { open: true } }),
		);
	});

	it("creates nothing for an ask that takes no note (text, wake) or without an ask", () => {
		expect(note.command(contextOf({ askId: "ask_1" }))).toBeNull();
		expect(note.command(emptyActionContext)).toBeNull();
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
