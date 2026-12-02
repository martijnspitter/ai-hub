import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { viewScopeEnded } from "@/core/store/view-scope";
import { EndViewScopeCommand, endViewScopeHandler } from "../end-view-scope.command";

describe("EndViewScopeCommand handler", () => {
	it("dispatches viewScopeEnded exactly once", async () => {
		const dispatched: UnknownAction[] = [];

		await endViewScopeHandler(EndViewScopeCommand({ scope: "s1" }), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([viewScopeEnded("s1")]);
	});
});
