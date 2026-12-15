import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import { fakeScheduledMessagesAdapter } from "../../adapters/scheduled-messages.adapter.fake";
import {
	createSendScheduledMessageNowHandler,
	SendScheduledMessageNowCommand,
} from "../send-scheduled-message-now.command";

const command = withIdempotencyKey(SendScheduledMessageNowCommand({ id: "sch_1" }), "key-1");

describe("SendScheduledMessageNowCommand handler", () => {
	it("is a remote command", () => {
		expect(SendScheduledMessageNowCommand({ id: "sch_1" })).toMatchObject({
			type: "send_scheduled_message_now",
			kind: "remote",
		});
	});

	it("posts it now and dispatches nothing: it leaves the list with the message.posted that carries its id", async () => {
		const sent: string[][] = [];
		const dispatched: UnknownAction[] = [];
		const handler = createSendScheduledMessageNowHandler(
			fakeScheduledMessagesAdapter({ sendNow: async (id, key) => void sent.push([id, key]) }),
		);
		await handler(command, { dispatch: (a) => dispatched.push(a) });
		expect(sent).toEqual([["sch_1", "key-1"]]);
		expect(dispatched).toHaveLength(0);
	});

	it("passes the hub's refusal on", async () => {
		const handler = createSendScheduledMessageNowHandler(
			fakeScheduledMessagesAdapter({ sendNow: () => Promise.reject(new Error("refused")) }),
		);
		await expect(handler(command, { dispatch: () => undefined })).rejects.toThrow("refused");
	});
});
