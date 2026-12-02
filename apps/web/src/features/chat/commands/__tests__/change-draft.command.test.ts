import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { draftChanged } from "../../store/drafts.slice";
import { ChangeDraftCommand, changeDraftHandler } from "../change-draft.command";

describe("ChangeDraftCommand handler", () => {
	it("dispatches draftChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const change = { scope: "s1", change: { text: "hi", caret: 2 } };

		await changeDraftHandler(ChangeDraftCommand(change), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([draftChanged(change)]);
	});
});
