import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { recentRemembered } from "../../store/command-centre.slice";
import { RememberRecentCommand, rememberRecentHandler } from "../remember-recent.command";

describe("RememberRecentCommand handler", () => {
	it("dispatches recentRemembered exactly once", async () => {
		const dispatched: UnknownAction[] = [];

		await rememberRecentHandler(RememberRecentCommand("action:nav.inbox"), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([recentRemembered("action:nav.inbox")]);
	});
});
