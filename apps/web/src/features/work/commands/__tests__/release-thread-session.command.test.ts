import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import {
	createReleaseThreadSessionHandler,
	ReleaseThreadSessionCommand,
} from "../release-thread-session.command";

describe("ReleaseThreadSessionCommand handler", () => {
	it("is the remote release_thread_session command", () => {
		expect(ReleaseThreadSessionCommand({ sessionId: "ses_1" })).toMatchObject({
			type: "release_thread_session",
			kind: "remote",
		});
	});

	it("ends the session with the command's idempotency key and predicts nothing", async () => {
		const dispatched: UnknownAction[] = [];
		const released: [string, string][] = [];
		const handler = createReleaseThreadSessionHandler({
			getWorkStatus: async () => {
				throw new Error("not used");
			},
			releaseThreadSession: async (id, key) => {
				released.push([id, key]);
			},
		});
		await handler(
			withIdempotencyKey(ReleaseThreadSessionCommand({ sessionId: "ses_1" }), "key-1"),
			{
				dispatch: (a) => dispatched.push(a),
			},
		);
		expect(released).toEqual([["ses_1", "key-1"]]);
		expect(dispatched).toEqual([]);
	});
});
