import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IInboxAdapter } from "../../adapters/inbox.adapter";
import { inboxThreadReading } from "../../store/inbox.slice";
import { createMarkThreadReadHandler, MarkThreadReadCommand } from "../mark-thread-read.command";

describe("MarkThreadReadCommand handler", () => {
	it("is the remote mark_thread_read command", () => {
		expect(MarkThreadReadCommand({ threadId: "msg_1", upToSeq: 42 })).toMatchObject({
			type: "mark_thread_read",
			kind: "remote",
		});
	});

	it("hides the thread's items at once (one dispatch) and marks it read with the command's key", async () => {
		const dispatched: UnknownAction[] = [];
		const calls: [string, number, string][] = [];
		const adapter: IInboxAdapter = {
			listInbox: () => Promise.reject(new Error("not used")),
			answerAsk: () => Promise.reject(new Error("not used")),
			completeInboxItem: () => Promise.reject(new Error("not used")),
			markThreadRead: async (threadId, upToSeq, key) => {
				calls.push([threadId, upToSeq, key]);
			},
		};

		await createMarkThreadReadHandler(adapter)(
			withIdempotencyKey(MarkThreadReadCommand({ threadId: "msg_1", upToSeq: 42 }), "k1"),
			{ dispatch: (action) => dispatched.push(action) },
		);

		expect(dispatched).toEqual([inboxThreadReading("msg_1")]);
		expect(calls).toEqual([["msg_1", 42, "k1"]]);
	});
});
