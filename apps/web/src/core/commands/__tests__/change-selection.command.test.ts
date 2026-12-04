import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { selectionChanged } from "@/core/store/selection.slice";
import { ChangeSelectionCommand, changeSelectionHandler } from "../change-selection.command";

describe("ChangeSelectionCommand handler", () => {
	it("dispatches selectionChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const payload = { scope: "s1", move: "next" as const, ids: ["a", "b"] };

		await changeSelectionHandler(ChangeSelectionCommand(payload), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([selectionChanged(payload)]);
	});
});
