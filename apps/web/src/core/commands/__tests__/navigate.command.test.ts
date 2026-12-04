import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { createNavigateHandler, NavigateCommand } from "../navigate.command";

describe("NavigateCommand handler", () => {
	it("goes to the path and dispatches nothing", async () => {
		const dispatched: UnknownAction[] = [];
		const went: string[] = [];

		await createNavigateHandler((path) => went.push(path))(NavigateCommand({ path: "/inbox" }), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(went).toEqual(["/inbox"]);
		expect(dispatched).toEqual([]);
	});
});
