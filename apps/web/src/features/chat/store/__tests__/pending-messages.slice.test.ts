import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import {
	messageSending,
	pendingMessageDiscarded,
	pendingMessageSettled,
	pendingMessagesReducer,
	selectPendingMessages,
} from "../pending-messages.slice";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const sending = messageSending({
	clientId: "key-1",
	spaceId: "spc_dev",
	threadId: null,
	author: anna,
	body: "Hi",
	createdAt: "2026-12-01T10:00:00Z",
});
const posted = (messageId: string): HubEvent => ({
	seq: 1,
	id: "evt_1",
	type: "message.posted",
	occurred_at: "2026-12-01T10:00:01Z",
	actor: anna,
	subject: `thread:${messageId}`,
	payload: { message_id: messageId, thread_id: messageId, space_id: "spc_dev", body: "Hi" },
});
const all = (state: ReturnType<typeof pendingMessagesReducer>) =>
	selectPendingMessages({ pendingMessages: state });

describe("pending messages slice", () => {
	it("shows a message until its message.posted event arrives", () => {
		let state = pendingMessagesReducer(undefined, sending);
		expect(all(state)).toMatchObject([{ clientId: "key-1", status: "sending" }]);

		state = pendingMessagesReducer(
			state,
			pendingMessageSettled({ clientId: "key-1", result: { ok: true, messageId: "msg_1" } }),
		);
		state = pendingMessagesReducer(state, eventsReceived([posted("msg_other")]));
		expect(all(state)).toHaveLength(1);

		state = pendingMessagesReducer(state, eventsReceived([posted("msg_1")]));
		expect(all(state)).toEqual([]);
	});

	it("keeps a refused message with its problem until it is retried or discarded", () => {
		const failure = { code: "secret_detected", title: "Secret detected", hint: "Remove it." };
		let state = pendingMessagesReducer(undefined, sending);
		state = pendingMessagesReducer(
			state,
			pendingMessageSettled({ clientId: "key-1", result: { ok: false, failure } }),
		);
		expect(all(state)).toMatchObject([{ status: "failed", failure }]);

		state = pendingMessagesReducer(state, sending);
		expect(all(state)).toMatchObject([{ status: "sending", failure: null }]);

		state = pendingMessagesReducer(state, pendingMessageDiscarded("key-1"));
		expect(all(state)).toEqual([]);
	});
});
