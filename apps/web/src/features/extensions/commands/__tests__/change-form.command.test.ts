import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { formChanged } from "../../store/extensions.slice";
import { ChangeFormCommand, changeFormHandler } from "../change-form.command";

describe("ChangeFormCommand handler", () => {
	it("dispatches formChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const change = { scope: "s1", change: { values: { ticket: "430" } } };
		await changeFormHandler(ChangeFormCommand(change), { dispatch: (a) => dispatched.push(a) });
		expect(dispatched).toEqual([formChanged(change)]);
	});
});
