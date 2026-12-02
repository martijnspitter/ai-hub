import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IInboxAdapter } from "../adapters/inbox.adapter";
import { inboxItemCompleting } from "../store/inbox.slice";
import { AnswerAskCommand, createAnswerAskHandler } from "./answer-ask.command";

describe("AnswerAskCommand handler", () => {
	it("is the remote answer_ask command", () => {
		expect(AnswerAskCommand({ itemId: "inb_1", askId: "ask_1", answer: "approve" })).toMatchObject({
			type: "answer_ask",
			kind: "remote",
		});
	});

	it("hides the ask's item at once (one dispatch) and answers with the command's key", async () => {
		const dispatched: UnknownAction[] = [];
		const calls: string[][] = [];
		const adapter: IInboxAdapter = {
			listInbox: () => Promise.reject(new Error("not used")),
			completeInboxItem: () => Promise.reject(new Error("not used")),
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

		expect(dispatched).toEqual([inboxItemCompleting("inb_1")]);
		expect(calls).toEqual([["ask_1", "deny", "k1"]]);
	});
});
