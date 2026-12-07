import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { threadOverviewLoaded } from "../../store/thread-overview.slice";
import type { ThreadOverview } from "../../types/overview.types";
import {
	createGetThreadOverviewHandler,
	GetThreadOverviewCommand,
} from "../get-thread-overview.command";

const overview: ThreadOverview = {
	threadId: "msg_1",
	state: "open",
	agents: [],
	waitingOn: [],
	references: [],
	participants: [],
	status: null,
	topics: {
		counts: { total: 0, done: 0, inProgress: 0, notStarted: 0, stuck: 0, waiting: 0 },
		items: [],
	},
	activity: { items: [], more: false },
};

describe("GetThreadOverviewCommand handler", () => {
	it("is the remote get_thread_overview command", () => {
		expect(GetThreadOverviewCommand({ threadId: "msg_1", activityLimit: 20 })).toMatchObject({
			type: "get_thread_overview",
			kind: "remote",
		});
	});

	it("reads the overview with its limit and dispatches it once", async () => {
		const asked: Array<[string, number]> = [];
		const handler = createGetThreadOverviewHandler({
			async getThreadOverview(threadId, limit) {
				asked.push([threadId, limit]);
				return overview;
			},
		});
		const dispatched: UnknownAction[] = [];
		const result = await handler(
			GetThreadOverviewCommand({ threadId: "msg_1", activityLimit: 40 }),
			{
				dispatch: (action) => dispatched.push(action),
			},
		);
		expect(result).toBe(overview);
		expect(asked).toEqual([["msg_1", 40]]);
		expect(dispatched).toEqual([threadOverviewLoaded(overview)]);
	});
});
