import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { createNavigateHandler, NavigateCommand } from "../navigate.command";

describe("NavigateCommand handler", () => {
	it("goes to the path and dispatches nothing", async () => {
		const dispatched: UnknownAction[] = [];
		const went: (string | boolean)[][] = [];

		await createNavigateHandler((path, replace) => went.push([path, replace]))(
			NavigateCommand({ path: "/inbox" }),
			{
				dispatch: (action) => dispatched.push(action),
			},
		);

		expect(went).toEqual([["/inbox", false]]);
		expect(dispatched).toEqual([]);
	});

	it("can replace the current history entry", async () => {
		const went: (string | boolean)[][] = [];

		await createNavigateHandler((path, replace) => went.push([path, replace]))(
			NavigateCommand({ path: "/channels/dev/threads/msg_1", replace: true }),
			{ dispatch: () => {} },
		);

		expect(went).toEqual([["/channels/dev/threads/msg_1", true]]);
	});
});
