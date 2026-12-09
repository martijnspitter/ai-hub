import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { placementDraftChanged } from "../../store/placements.slice";
import {
	ChangePlacementDraftCommand,
	changePlacementDraftHandler,
} from "../change-placement-draft.command";

describe("ChangePlacementDraftCommand handler", () => {
	it("dispatches placementDraftChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const change = {
			scope: "s1",
			key: "run_a/repo_web",
			change: { mode: "folder", folder: "/x" },
		} as const;
		await changePlacementDraftHandler(ChangePlacementDraftCommand(change), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(dispatched).toEqual([placementDraftChanged(change)]);
	});
});
