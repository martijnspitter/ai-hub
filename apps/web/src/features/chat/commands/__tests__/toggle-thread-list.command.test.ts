import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { threadListToggled } from "../../store/hidden-thread-lists.slice";
import { ToggleThreadListCommand, toggleThreadListHandler } from "../toggle-thread-list.command";

describe("ToggleThreadListCommand handler", () => {
	it("dispatches threadListToggled exactly once", async () => {
		const dispatched: UnknownAction[] = [];

		await toggleThreadListHandler(ToggleThreadListCommand("s1"), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([threadListToggled("s1")]);
	});
});
