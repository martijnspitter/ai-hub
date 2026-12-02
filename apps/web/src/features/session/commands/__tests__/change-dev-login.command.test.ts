import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { devLoginChanged } from "../../store/dev-login.slice";
import { ChangeDevLoginCommand, changeDevLoginHandler } from "../change-dev-login.command";

describe("ChangeDevLoginCommand handler", () => {
	it("dispatches devLoginChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const change = { scope: "s1", change: { email: "anna@acme.test" } };

		await changeDevLoginHandler(ChangeDevLoginCommand(change), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([devLoginChanged(change)]);
	});
});
