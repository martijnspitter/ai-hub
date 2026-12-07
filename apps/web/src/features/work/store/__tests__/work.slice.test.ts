import { describe, expect, it } from "vitest";
import { eventsReceived } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { WorkStatus } from "../../types/work.types";
import { workReducer, workStatusLoaded } from "../work.slice";

const status: WorkStatus = {
	agent: { id: "agt_anna", handle: "anna/agent", displayName: "Anna's agent" },
	items: [],
	swarms: [],
	tasks: [],
};

const event = (type: string) => ({
	seq: 1,
	type,
	payload: {},
	occurred_at: "2026-12-01T10:00:00Z",
	subject: "x",
	scope: "org",
	actor: null,
});

describe("work slice", () => {
	it("keeps the work as last read and forgets it on sign-out", () => {
		let state = workReducer(undefined, workStatusLoaded(status));
		expect(state.status).toEqual(status);
		state = workReducer(state, signedOut());
		expect(state).toEqual({ status: null, changes: 0, stopConfirmation: null });
	});

	it("counts the events that change the work: sessions, asks, handoffs, status cards", () => {
		const changing = [
			"thread_session.released",
			"ask.created",
			"handoff.finished",
			"message.card_updated",
			"thread.closed",
			"thread.archived",
			"thread.reopened",
		];
		for (const type of changing) {
			const state = workReducer(undefined, eventsReceived([event(type)] as never));
			expect(state.changes, type).toBe(1);
		}
	});

	it("ignores events that don't change it", () => {
		const state = workReducer(undefined, eventsReceived([event("channel.created")] as never));
		expect(state.changes).toBe(0);
	});
});
