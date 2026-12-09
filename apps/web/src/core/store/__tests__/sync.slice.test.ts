import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "../events";
import { bootstrapReceived, signedOut } from "../session";
import { connectionChanged, streamReconnected, syncReducer } from "../sync.slice";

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
		expect(syncReducer(undefined, { type: "init" })).toEqual({
			cursor: null,
			connection: "idle",
			reconnects: 0,
		});
	});

	it("advances the cursor to the highest seq in a batch and never moves it back", () => {
		let state = syncReducer(undefined, eventsReceived([event(3), event(5), event(4)]));
		expect(state.cursor).toBe(5);

		state = syncReducer(state, eventsReceived([event(2)]));
		expect(state.cursor).toBe(5);
	});

	it("starts from the bootstrap seq and forgets the cursor on sign-out", () => {
		const bootstrap = (seq: number) =>
			bootstrapReceived({
				me: {
					user: {
						id: "usr_anna",
						handle: "anna",
						display_name: "Anna",
						email: "anna@acme.test",
						role: "admin",
						created_at: "2026-12-01T10:00:00Z",
					},
					agent: {
						id: "agt_anna",
						kind: "personal",
						handle: "anna/agent",
						display_name: "Anna's agent",
						created_at: "2026-12-01T10:00:00Z",
					},
					acting_as: { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" },
				},
				channels: [],
				seq,
				inbox_pending: 0,
				connected_services: [],
			});
		let state = syncReducer(undefined, bootstrap(42));
		expect(state.cursor).toBe(42);

		state = syncReducer(syncReducer(state, eventsReceived([event(44)])), bootstrap(43));
		expect(state.cursor).toBe(44);

		expect(syncReducer(state, signedOut()).cursor).toBeNull();
	});

	it("counts reconnects", () => {
		let state = syncReducer(undefined, streamReconnected());
		state = syncReducer(state, streamReconnected());
		expect(state.reconnects).toBe(2);
	});

	it("tracks the connection status", () => {
		const state = syncReducer(undefined, connectionChanged("open"));
		expect(state.connection).toBe("open");
	});
});
