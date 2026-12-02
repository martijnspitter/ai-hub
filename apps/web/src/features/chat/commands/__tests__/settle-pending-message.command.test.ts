import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { pendingMessageSettled } from "../../store/pending-messages.slice";
import {
	SettlePendingMessageCommand,
	settlePendingMessageHandler,
} from "../settle-pending-message.command";

describe("SettlePendingMessageCommand handler", () => {
	it("dispatches pendingMessageSettled exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const payload = { clientId: "key-1", result: { ok: true, messageId: "msg_1" } } as const;

		await settlePendingMessageHandler(SettlePendingMessageCommand(payload), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([pendingMessageSettled(payload)]);
	});
});
