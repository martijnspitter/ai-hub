import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IInboxAdapter } from "../../adapters/inbox.adapter";
import { inboxItemCompleting } from "../../store/inbox.slice";
import {
	CompleteInboxItemCommand,
	createCompleteInboxItemHandler,
} from "../complete-inbox-item.command";

describe("CompleteInboxItemCommand handler", () => {
	it("is the remote complete_inbox_item command", () => {
		expect(CompleteInboxItemCommand({ itemId: "inb_1" })).toMatchObject({
			type: "complete_inbox_item",
			kind: "remote",
		});
	});

	it("hides the item at once (one dispatch) and completes it with the command's key", async () => {
		const dispatched: UnknownAction[] = [];
		const calls: string[][] = [];
		const adapter: IInboxAdapter = {
			listInbox: () => Promise.reject(new Error("not used")),
			answerAsk: () => Promise.reject(new Error("not used")),
			markThreadRead: () => Promise.reject(new Error("not used")),
			completeInboxItem: async (...args) => {
				calls.push(args);
			},
		};

		await createCompleteInboxItemHandler(adapter)(
			withIdempotencyKey(CompleteInboxItemCommand({ itemId: "inb_1" }), "k1"),
			{ dispatch: (action) => dispatched.push(action) },
		);

		expect(dispatched).toEqual([inboxItemCompleting("inb_1")]);
		expect(calls).toEqual([["inb_1", "k1"]]);
	});
});
