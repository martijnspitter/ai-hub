import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IEventStreamAdapter } from "@/core/adapters/event-stream.adapter";
import { HubUnreachable } from "@/core/adapters/hub-api.adapter";
import { bootstrapReceived, type HubBootstrap, signedOut } from "@/core/store/session";
import type { ISessionAdapter } from "../../adapters/session.adapter";
import { createGetBootstrapHandler, GetBootstrapCommand } from "../get-bootstrap.command";

const snapshot: HubBootstrap = {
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
	seq: 42,
	inbox_pending: 0,
	connected_services: [],
};

function run(getBootstrap: ISessionAdapter["getBootstrap"]) {
	const dispatched: UnknownAction[] = [];
	const started: Array<number | null> = [];
	const adapter: ISessionAdapter = {
		getBootstrap,
		createDevSession: async () => {},
		deleteSession: async () => {},
		getMe: () => Promise.reject(new Error("unused")),
		setMe: () => Promise.reject(new Error("unused")),
	};
	const stream: IEventStreamAdapter = { start: (cursor) => started.push(cursor), stop: () => {} };
	const result = createGetBootstrapHandler(adapter, stream)(GetBootstrapCommand(), {
		dispatch: (action) => dispatched.push(action),
	});
	return { result, dispatched, started };
}

describe("GetBootstrapCommand handler", () => {
	it("is the remote get_bootstrap command", () => {
		expect(GetBootstrapCommand()).toMatchObject({ type: "get_bootstrap", kind: "remote" });
	});

	it("dispatches the snapshot once and follows the stream from its seq", async () => {
		const { result, dispatched, started } = run(async () => snapshot);

		await expect(result).resolves.toBe(true);
		expect(dispatched).toEqual([bootstrapReceived(snapshot)]);
		expect(started).toEqual([42]);
	});

	it("dispatches signedOut once and doesn't stream without a session", async () => {
		const { result, dispatched, started } = run(async () => null);

		await expect(result).resolves.toBe(false);
		expect(dispatched).toEqual([signedOut()]);
		expect(started).toEqual([]);
	});

	it("dispatches nothing when the hub is unreachable", async () => {
		const unreachable = new HubUnreachable(new TypeError("Failed to fetch"));
		const { result, dispatched, started } = run(() => Promise.reject(unreachable));

		await expect(result).rejects.toBe(unreachable);
		expect(dispatched).toHaveLength(0);
		expect(started).toEqual([]);
	});
});
