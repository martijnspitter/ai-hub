import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { drawerChanged } from "@/core/store/layout.slice";
import { ChangeDrawerCommand, changeDrawerHandler } from "../change-drawer.command";

describe("ChangeDrawerCommand handler", () => {
	it("dispatches drawerChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];

		await changeDrawerHandler(ChangeDrawerCommand({ open: true }), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([drawerChanged(true)]);
	});
});
