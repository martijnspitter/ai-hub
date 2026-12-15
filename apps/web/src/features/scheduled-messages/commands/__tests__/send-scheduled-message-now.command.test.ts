import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { fakeScheduledMessagesAdapter } from "../../adapters/scheduled-messages.adapter.fake";
import { scheduledMessageRemoved } from "../../store/scheduled-messages.slice";
import {
	createSendScheduledMessageNowHandler,
	SendScheduledMessageNowCommand,
} from "../send-scheduled-message-now.command";

describe("SendScheduledMessageNowCommand handler", () => {
	it("is a remote command", () => {
		expect(SendScheduledMessageNowCommand({ id: "sch_1" })).toMatchObject({
			type: "send_scheduled_message_now",
			kind: "remote",
		});
	});

	it("posts it now, then drops it from the list with one dispatch", async () => {
		const sent: string[] = [];
		const dispatched: UnknownAction[] = [];
		const handler = createSendScheduledMessageNowHandler(
			fakeScheduledMessagesAdapter({ sendNow: async (id) => void sent.push(id) }),
		);
		await handler(SendScheduledMessageNowCommand({ id: "sch_1" }), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(sent).toEqual(["sch_1"]);
		expect(dispatched).toEqual([scheduledMessageRemoved("sch_1")]);
	});

	it("keeps it in the list when the hub refuses", async () => {
		const dispatched: UnknownAction[] = [];
		const handler = createSendScheduledMessageNowHandler(
			fakeScheduledMessagesAdapter({ sendNow: () => Promise.reject(new Error("refused")) }),
		);
		await expect(
			handler(SendScheduledMessageNowCommand({ id: "sch_1" }), {
				dispatch: (a) => dispatched.push(a),
			}),
		).rejects.toThrow("refused");
		expect(dispatched).toEqual([]);
	});
});
