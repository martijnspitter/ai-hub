import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { activityLimitChanged } from "../../store/thread-overview.slice";
import {
	ChangeActivityLimitCommand,
	createChangeActivityLimitHandler,
} from "../change-activity-limit.command";

describe("ChangeActivityLimitCommand handler", () => {
	it("is a local command that dispatches the new limit once", () => {
		const command = ChangeActivityLimitCommand({ threadId: "msg_1", limit: 40 });
		expect(command).toMatchObject({ type: "change_activity_limit", kind: "local" });
		const dispatched: UnknownAction[] = [];
		createChangeActivityLimitHandler()(command, { dispatch: (a) => dispatched.push(a) });
		expect(dispatched).toEqual([activityLimitChanged({ threadId: "msg_1", limit: 40 })]);
	});
});
