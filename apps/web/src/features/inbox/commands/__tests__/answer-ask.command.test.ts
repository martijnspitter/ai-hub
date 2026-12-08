import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IInboxAdapter } from "../../adapters/inbox.adapter";
import { askAnswering } from "../../store/pending-answers.slice";
import { AnswerAskCommand, createAnswerAskHandler } from "../answer-ask.command";

describe("AnswerAskCommand handler", () => {
	it("is the remote answer_ask command", () => {
		expect(AnswerAskCommand({ itemId: "inb_1", askId: "ask_1", answer: "approve" })).toMatchObject({
			type: "answer_ask",
			kind: "remote",
		});
	});

	it("marks the answer as sending, which hides the ask's item at once (one dispatch), and answers with the command's key", async () => {
		const dispatched: UnknownAction[] = [];
		const calls: unknown[][] = [];
		const adapter: IInboxAdapter = {
			listInbox: () => Promise.reject(new Error("not used")),
			completeInboxItem: () => Promise.reject(new Error("not used")),
			markThreadRead: () => Promise.reject(new Error("not used")),
			answerAsk: async (...args) => {
				calls.push(args);
			},
		};

		await createAnswerAskHandler(adapter)(
			withIdempotencyKey(
				AnswerAskCommand({ itemId: "inb_1", askId: "ask_1", answer: "deny" }),
				"k1",
			),
			{ dispatch: (action) => dispatched.push(action) },
		);

		expect(dispatched).toEqual([askAnswering({ itemId: "inb_1", askId: "ask_1" })]);
		expect(calls).toEqual([["ask_1", "deny", "k1", undefined]]);
	});

	it("answers from an approval card: sending, with no item to hide (one dispatch)", async () => {
		const dispatched: UnknownAction[] = [];
		const calls: unknown[][] = [];
		const adapter: IInboxAdapter = {
			listInbox: () => Promise.reject(new Error("not used")),
			completeInboxItem: () => Promise.reject(new Error("not used")),
			markThreadRead: () => Promise.reject(new Error("not used")),
			answerAsk: async (...args) => {
				calls.push(args);
			},
		};

		await createAnswerAskHandler(adapter)(
			withIdempotencyKey(
				AnswerAskCommand({ itemId: null, askId: "ask_1", answer: "approve" }),
				"k2",
			),
			{ dispatch: (action) => dispatched.push(action) },
		);

		expect(dispatched).toEqual([askAnswering({ itemId: null, askId: "ask_1" })]);
		expect(calls).toEqual([["ask_1", "approve", "k2", undefined]]);
	});

	it("sends the note with the answer, as one command (#406; one dispatch)", async () => {
		const dispatched: UnknownAction[] = [];
		const calls: unknown[][] = [];
		const adapter: IInboxAdapter = {
			listInbox: () => Promise.reject(new Error("not used")),
			completeInboxItem: () => Promise.reject(new Error("not used")),
			markThreadRead: () => Promise.reject(new Error("not used")),
			answerAsk: async (...args) => {
				calls.push(args);
			},
		};

		await createAnswerAskHandler(adapter)(
			withIdempotencyKey(
				AnswerAskCommand({
					itemId: null,
					askId: "ask_1",
					answer: "approve",
					note: "Keep the old endpoint for a week.",
				}),
				"k3",
			),
			{ dispatch: (action) => dispatched.push(action) },
		);

		expect(dispatched).toHaveLength(1);
		expect(calls).toEqual([["ask_1", "approve", "k3", "Keep the old endpoint for a week."]]);
	});
});
