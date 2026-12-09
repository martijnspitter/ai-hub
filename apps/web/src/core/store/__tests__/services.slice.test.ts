import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "../events";
import { selectServiceConnected, servicesReducer } from "../services.slice";
import { bootstrapReceived, type HubBootstrap, signedOut } from "../session";

const actor = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;

const bootstrap = (connected: string[]): HubBootstrap => ({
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
		acting_as: actor,
	},
	channels: [],
	seq: 1,
	inbox_pending: 0,
	connected_services: connected,
});

const created = (seq: number, kind: string): HubEvent => ({
	seq,
	id: `evt_${seq}`,
	type: "connection.created",
	occurred_at: "2026-12-01T10:00:00Z",
	actor,
	subject: "connection:con_1",
	payload: { connection_id: "con_1", kind, app_id: 1, installation_id: 2 },
});

const revoked = (seq: number, kind: string): HubEvent => ({
	seq,
	id: `evt_${seq}`,
	type: "connection.revoked",
	occurred_at: "2026-12-01T10:00:00Z",
	actor,
	subject: "connection:con_1",
	payload: { connection_id: "con_1", kind },
});

const connected = (state: ReturnType<typeof servicesReducer>, kind: string) =>
	selectServiceConnected(kind)({ services: state });

describe("services slice", () => {
	it("starts with nothing connected", () => {
		expect(connected(servicesReducer(undefined, { type: "init" }), "linear")).toBe(false);
	});

	it("is seeded by the bootstrap", () => {
		const state = servicesReducer(undefined, bootstrapReceived(bootstrap(["github", "linear"])));
		expect(connected(state, "linear")).toBe(true);
		expect(connected(state, "github")).toBe(true);
	});

	it("follows connection.created and connection.revoked, and a repeat changes nothing", () => {
		let state = servicesReducer(undefined, bootstrapReceived(bootstrap([])));
		state = servicesReducer(state, eventsReceived([created(2, "linear"), created(3, "linear")]));
		expect(state.connected).toEqual(["linear"]);
		state = servicesReducer(state, eventsReceived([revoked(4, "linear")]));
		expect(connected(state, "linear")).toBe(false);
	});

	it("forgets on sign-out", () => {
		const state = servicesReducer(
			servicesReducer(undefined, bootstrapReceived(bootstrap(["linear"]))),
			signedOut(),
		);
		expect(state.connected).toEqual([]);
	});
});
