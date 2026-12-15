import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import type { ScheduledMessage } from "../../types/scheduled-message.types";
import {
	scheduledMessageRemoved,
	scheduledMessageSaved,
	scheduledMessagesLoaded,
	scheduledMessagesReducer,
	selectScheduledById,
	selectScheduledLoaded,
} from "../scheduled-messages.slice";

const message = (id: string, body = "Hello"): ScheduledMessage => ({
	id,
	target: { kind: "channel", spaceId: "spc_dev", threadId: null, where: "#dev", threadTitle: "" },
	body,
	sendAt: "2026-12-17T08:00:00Z",
	state: "pending",
});
const root = (state: ReturnType<typeof scheduledMessagesReducer>) => ({ scheduledMessages: state });

describe("scheduled messages slice", () => {
	it("is not loaded until the first read answered", () => {
		const state = scheduledMessagesReducer(undefined, { type: "init" });
		expect(selectScheduledLoaded(root(state))).toBe(false);
		expect(selectScheduledById(root(state))).toEqual({});
	});

	it("a read replaces the whole list", () => {
		let state = scheduledMessagesReducer(undefined, scheduledMessageSaved(message("sch_1")));
		state = scheduledMessagesReducer(state, scheduledMessagesLoaded([message("sch_2")]));
		expect(Object.keys(selectScheduledById(root(state)))).toEqual(["sch_2"]);
		expect(selectScheduledLoaded(root(state))).toBe(true);
	});

	it("a saved message is added, or replaces the one with its id", () => {
		let state = scheduledMessagesReducer(undefined, scheduledMessageSaved(message("sch_1")));
		state = scheduledMessagesReducer(state, scheduledMessageSaved(message("sch_1", "Edited")));
		expect(selectScheduledById(root(state)).sch_1?.body).toBe("Edited");
	});

	it("a removed message is gone", () => {
		let state = scheduledMessagesReducer(undefined, scheduledMessageSaved(message("sch_1")));
		state = scheduledMessagesReducer(state, scheduledMessageRemoved("sch_1"));
		expect(selectScheduledById(root(state))).toEqual({});
	});

	it("is forgotten on sign-out: they are only yours", () => {
		let state = scheduledMessagesReducer(undefined, scheduledMessagesLoaded([message("sch_1")]));
		state = scheduledMessagesReducer(state, signedOut());
		expect(selectScheduledById(root(state))).toEqual({});
		expect(selectScheduledLoaded(root(state))).toBe(false);
	});
});
