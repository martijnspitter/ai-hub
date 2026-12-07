import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { profileFormChanged } from "../../store/profile-form.slice";
import { ChangeProfileFormCommand, changeProfileFormHandler } from "../change-profile-form.command";

describe("ChangeProfileFormCommand handler", () => {
	it("dispatches profileFormChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const change = { scope: "s1", change: { displayName: "Anna de Vries" } };
		await changeProfileFormHandler(ChangeProfileFormCommand(change), {
			dispatch: (action) => dispatched.push(action),
		});
		expect(dispatched).toEqual([profileFormChanged(change)]);
	});
});
