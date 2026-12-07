import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IEventStreamAdapter } from "@/core/adapters/event-stream.adapter";
import { HubApiProblem } from "@/core/adapters/hub-api.adapter";
import { signedOut } from "@/core/store/session";
import type { ISessionAdapter } from "../../adapters/session.adapter";
import { createDeleteSessionHandler, DeleteSessionCommand } from "../delete-session.command";

function run(deleteSession: ISessionAdapter["deleteSession"]) {
	const dispatched: UnknownAction[] = [];
	let stopped = 0;
	const adapter: ISessionAdapter = {
		getBootstrap: async () => null,
		createDevSession: async () => {},
		deleteSession,
		getMe: () => Promise.reject(new Error("unused")),
		setMe: () => Promise.reject(new Error("unused")),
	};
	const stream: IEventStreamAdapter = {
		start: () => {},
		stop: () => {
			stopped++;
		},
	};
	const result = createDeleteSessionHandler(adapter, stream)(DeleteSessionCommand(), {
		dispatch: (action) => dispatched.push(action),
	});
	return { result, dispatched, stopped: () => stopped };
}

describe("DeleteSessionCommand handler", () => {
	it("is the remote delete_session command", () => {
		expect(DeleteSessionCommand()).toMatchObject({ type: "delete_session", kind: "remote" });
	});

	it("stops the stream and dispatches signedOut exactly once", async () => {
		const { result, dispatched, stopped } = run(async () => {});

		await result;
		expect(stopped()).toBe(1);
		expect(dispatched).toEqual([signedOut()]);
	});

	it("keeps the session when the hub refuses", async () => {
		const problem = new HubApiProblem({
			type: "about:blank",
			title: "Forbidden",
			status: 403,
			code: "csrf_header_missing",
		});
		const { result, dispatched, stopped } = run(() => Promise.reject(problem));

		await expect(result).rejects.toBe(problem);
		expect(stopped()).toBe(0);
		expect(dispatched).toHaveLength(0);
	});
});
