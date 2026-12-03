import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { profileDraftChanged } from "../../store/profiles.slice";
import {
	ChangeProfileDraftCommand,
	changeProfileDraftHandler,
} from "../change-profile-draft.command";

describe("ChangeProfileDraftCommand handler", () => {
	it("dispatches profileDraftChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const change = { scope: "s1", change: { tags: "api, payments" } };

		await changeProfileDraftHandler(ChangeProfileDraftCommand(change), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([profileDraftChanged(change)]);
	});
});
