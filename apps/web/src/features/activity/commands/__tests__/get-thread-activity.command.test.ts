import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { threadActivityLoaded } from "../../store/activity.slice";
import type { ThreadActivitySnapshot } from "../../types/activity.types";
import {
	createGetThreadActivityHandler,
	GetThreadActivityCommand,
} from "../get-thread-activity.command";

const snapshot: ThreadActivitySnapshot = {
	threadId: "msg_1",
	agents: [
		{
			agentId: "agt_anna",
			handle: "anna/agent",
			name: "Anna's agent",
			ownerName: "Anna",
			state: "working",
			runnerOffline: false,
			askId: null,
			since: "2026-12-01T10:00:00Z",
			queuedCount: 0,
			queuedMessageIds: [],
		},
	],
};

describe("GetThreadActivityCommand handler", () => {
	it("is the remote get_thread_activity command", () => {
		expect(GetThreadActivityCommand({ threadId: "msg_1" })).toMatchObject({
			type: "get_thread_activity",
			kind: "remote",
		});
	});

	it("reads the thread's activity and dispatches it once", async () => {
		const dispatched: UnknownAction[] = [];
		const asked: string[] = [];
		const handler = createGetThreadActivityHandler({
			getThreadActivity: async (threadId) => {
				asked.push(threadId);
				return snapshot;
			},
		});
		const result = await handler(GetThreadActivityCommand({ threadId: "msg_1" }), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(result).toEqual(snapshot);
		expect(asked).toEqual(["msg_1"]);
		expect(dispatched).toEqual([threadActivityLoaded(snapshot)]);
	});
});
