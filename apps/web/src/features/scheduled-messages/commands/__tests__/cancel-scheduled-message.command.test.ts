import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { fakeScheduledMessagesAdapter } from "../../adapters/scheduled-messages.adapter.fake";
import { scheduledMessageRemoved } from "../../store/scheduled-messages.slice";
import {
	CancelScheduledMessageCommand,
	createCancelScheduledMessageHandler,
} from "../cancel-scheduled-message.command";

describe("CancelScheduledMessageCommand handler", () => {
	it("is a remote command", () => {
		expect(CancelScheduledMessageCommand({ id: "sch_1" })).toMatchObject({
			type: "cancel_scheduled_message",
			kind: "remote",
		});
	});

	it("cancels it, then drops it from the list with one dispatch", async () => {
		const cancelled: string[] = [];
		const dispatched: UnknownAction[] = [];
		const handler = createCancelScheduledMessageHandler(
			fakeScheduledMessagesAdapter({ cancel: async (id) => void cancelled.push(id) }),
		);
		await handler(CancelScheduledMessageCommand({ id: "sch_1" }), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(cancelled).toEqual(["sch_1"]);
		expect(dispatched).toEqual([scheduledMessageRemoved("sch_1")]);
	});

	it("keeps it in the list when the hub refuses", async () => {
		const dispatched: UnknownAction[] = [];
		const handler = createCancelScheduledMessageHandler(
			fakeScheduledMessagesAdapter({ cancel: () => Promise.reject(new Error("refused")) }),
		);
		await expect(
			handler(CancelScheduledMessageCommand({ id: "sch_1" }), {
				dispatch: (a) => dispatched.push(a),
			}),
		).rejects.toThrow("refused");
		expect(dispatched).toEqual([]);
	});
});
