import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import { fakeScheduledMessagesAdapter } from "../../adapters/scheduled-messages.adapter.fake";
import {
	createEditScheduledMessageHandler,
	EditScheduledMessageCommand,
} from "../edit-scheduled-message.command";

const payload = { id: "sch_1", version: 2, sendAt: "2026-12-18T08:00:00.000Z" };
const command = withIdempotencyKey(EditScheduledMessageCommand(payload), "key-1");

describe("EditScheduledMessageCommand handler", () => {
	it("is a remote command", () => {
		expect(EditScheduledMessageCommand(payload)).toMatchObject({
			type: "edit_scheduled_message",
			kind: "remote",
		});
	});

	it("changes what was asked at the version read, and dispatches nothing: the change arrives as an event", async () => {
		const calls: unknown[][] = [];
		const dispatched: UnknownAction[] = [];
		const handler = createEditScheduledMessageHandler(
			fakeScheduledMessagesAdapter({ edit: async (...args) => void calls.push(args) }),
		);
		await handler(command, { dispatch: (a) => dispatched.push(a) });
		expect(calls).toEqual([[payload, "key-1"]]);
		expect(dispatched).toHaveLength(0);
	});

	it("passes the hub's refusal on", async () => {
		const handler = createEditScheduledMessageHandler(
			fakeScheduledMessagesAdapter({ edit: () => Promise.reject(new Error("refused")) }),
		);
		await expect(handler(command, { dispatch: () => undefined })).rejects.toThrow("refused");
	});
});
