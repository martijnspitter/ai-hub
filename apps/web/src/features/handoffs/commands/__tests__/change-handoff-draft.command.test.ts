import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { handoffDraftChanged } from "../../store/handoffs.slice";
import {
	ChangeHandoffDraftCommand,
	changeHandoffDraftHandler,
} from "../change-handoff-draft.command";

describe("ChangeHandoffDraftCommand handler", () => {
	it("dispatches handoffDraftChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const change = { threadId: "msg_1", change: { what: "Add it" } };

		await changeHandoffDraftHandler(ChangeHandoffDraftCommand(change), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([handoffDraftChanged(change)]);
	});
});
