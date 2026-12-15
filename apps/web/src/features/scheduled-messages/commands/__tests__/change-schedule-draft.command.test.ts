import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { scheduleDraftChanged } from "../../store/schedule-drafts.slice";
import {
	ChangeScheduleDraftCommand,
	changeScheduleDraftHandler,
} from "../change-schedule-draft.command";

describe("ChangeScheduleDraftCommand handler", () => {
	it("is a local command that dispatches scheduleDraftChanged exactly once", () => {
		const payload = { scope: "s1", change: { open: true, choice: "tomorrow" as const } };
		const dispatched: UnknownAction[] = [];
		void changeScheduleDraftHandler(ChangeScheduleDraftCommand(payload), {
			dispatch: (action) => dispatched.push(action),
		});
		expect(ChangeScheduleDraftCommand(payload).kind).toBe("local");
		expect(dispatched).toEqual([scheduleDraftChanged(payload)]);
	});
});
