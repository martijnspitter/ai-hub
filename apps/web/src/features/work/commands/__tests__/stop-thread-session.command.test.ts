import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import {
	createStopThreadSessionHandler,
	StopThreadSessionCommand,
} from "../stop-thread-session.command";

describe("StopThreadSessionCommand handler", () => {
	it("is the remote stop_thread_session command", () => {
		expect(StopThreadSessionCommand({ sessionId: "ses_1" })).toMatchObject({
			type: "stop_thread_session",
			kind: "remote",
		});
	});

	it("asks for the stop with the command's idempotency key and predicts nothing", async () => {
		const dispatched: UnknownAction[] = [];
		const stopped: [string, string][] = [];
		const handler = createStopThreadSessionHandler({
			getWorkStatus: async () => {
				throw new Error("not used");
			},
			stopThreadSession: async (id, key) => {
				stopped.push([id, key]);
			},
			stopSubAgent: async () => {
				throw new Error("not used");
			},
		});
		await handler(withIdempotencyKey(StopThreadSessionCommand({ sessionId: "ses_1" }), "key-1"), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(stopped).toEqual([["ses_1", "key-1"]]);
		expect(dispatched).toEqual([]);
	});
});
