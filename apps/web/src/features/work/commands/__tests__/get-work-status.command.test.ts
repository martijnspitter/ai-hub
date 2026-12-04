import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { workStatusLoaded } from "../../store/work.slice";
import type { WorkStatus } from "../../types/work.types";
import { createGetWorkStatusHandler, GetWorkStatusCommand } from "../get-work-status.command";

const status: WorkStatus = {
	agent: { id: "agt_anna", handle: "anna/agent", displayName: "Anna's agent" },
	items: [],
	swarms: [],
	tasks: [],
};

describe("GetWorkStatusCommand handler", () => {
	it("is the remote get_work_status command", () => {
		expect(GetWorkStatusCommand()).toMatchObject({ type: "get_work_status", kind: "remote" });
	});

	it("reads the work in progress and dispatches it once", async () => {
		const dispatched: UnknownAction[] = [];
		const handler = createGetWorkStatusHandler({
			getWorkStatus: async () => status,
			stopThreadSession: async () => {},
			stopSubAgent: async () => {},
		});
		const result = await handler(GetWorkStatusCommand(), { dispatch: (a) => dispatched.push(a) });
		expect(result).toEqual(status);
		expect(dispatched).toEqual([workStatusLoaded(status)]);
	});
});
