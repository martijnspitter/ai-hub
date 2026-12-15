import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { fakeScheduledMessagesAdapter } from "../../adapters/scheduled-messages.adapter.fake";
import { scheduledMessageSaved } from "../../store/scheduled-messages.slice";
import type { ScheduledMessage } from "../../types/scheduled-message.types";
import {
	createEditScheduledMessageHandler,
	EditScheduledMessageCommand,
} from "../edit-scheduled-message.command";

const edited: ScheduledMessage = {
	id: "sch_1",
	target: { kind: "channel", spaceId: "spc_dev", threadId: null, where: "#dev", threadTitle: "" },
	body: "Edited",
	sendAt: "2026-12-18T08:00:00.000Z",
	state: "pending",
};

describe("EditScheduledMessageCommand handler", () => {
	it("is a remote command", () => {
		expect(EditScheduledMessageCommand({ id: "sch_1" })).toMatchObject({
			type: "edit_scheduled_message",
			kind: "remote",
		});
	});

	it("changes what was asked, dispatches once and resolves to the message as it is now", async () => {
		const calls: unknown[] = [];
		const dispatched: UnknownAction[] = [];
		const handler = createEditScheduledMessageHandler(
			fakeScheduledMessagesAdapter({
				edit: async (input) => {
					calls.push(input);
					return edited;
				},
			}),
		);
		const payload = { id: "sch_1", sendAt: edited.sendAt };
		await expect(
			handler(EditScheduledMessageCommand(payload), { dispatch: (a) => dispatched.push(a) }),
		).resolves.toEqual(edited);
		expect(calls).toEqual([payload]);
		expect(dispatched).toEqual([scheduledMessageSaved(edited)]);
	});

	it("dispatches nothing when the hub refuses it", async () => {
		const dispatched: UnknownAction[] = [];
		const handler = createEditScheduledMessageHandler(
			fakeScheduledMessagesAdapter({ edit: () => Promise.reject(new Error("refused")) }),
		);
		await expect(
			handler(EditScheduledMessageCommand({ id: "sch_1" }), {
				dispatch: (a) => dispatched.push(a),
			}),
		).rejects.toThrow("refused");
		expect(dispatched).toEqual([]);
	});
});
