import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "./events";
import { connectionChanged, syncReducer } from "./sync.slice";

const event = (seq: number): HubEvent => ({
	seq,
	id: `evt_${seq}`,
	type: "channel.created",
	occurred_at: "2026-12-01T10:00:00Z",
	actor: { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" },
	subject: "space:spc_1",
	payload: {},
});

describe("sync slice", () => {
	it("starts idle without a cursor", () => {
		expect(syncReducer(undefined, { type: "init" })).toEqual({ cursor: null, connection: "idle" });
	});

	it("advances the cursor to the highest seq in a batch and never moves it back", () => {
		let state = syncReducer(undefined, eventsReceived([event(3), event(5), event(4)]));
		expect(state.cursor).toBe(5);

		state = syncReducer(state, eventsReceived([event(2)]));
		expect(state.cursor).toBe(5);
	});

	it("tracks the connection status", () => {
		const state = syncReducer(undefined, connectionChanged("open"));
		expect(state.connection).toBe("open");
	});
});
