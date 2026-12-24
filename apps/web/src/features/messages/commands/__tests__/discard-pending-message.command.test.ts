import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { pendingMessageDiscarded } from "../../store/pending-messages.slice";
import {
	DiscardPendingMessageCommand,
	discardPendingMessageHandler,
} from "../discard-pending-message.command";

describe("DiscardPendingMessageCommand handler", () => {
	it("dispatches pendingMessageDiscarded exactly once", async () => {
		const dispatched: UnknownAction[] = [];

		await discardPendingMessageHandler(DiscardPendingMessageCommand({ clientId: "key-1" }), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([pendingMessageDiscarded("key-1")]);
	});
});
