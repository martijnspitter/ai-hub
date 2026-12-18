import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { diffViewChanged } from "../../store/diff-views.slice";
import { ChangeDiffViewCommand, changeDiffViewHandler } from "../change-diff-view.command";

describe("ChangeDiffViewCommand handler", () => {
	it("dispatches diffViewChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const payload = { diffId: "art_1", change: { kind: "toggleViewed", path: "a.ts" } } as const;

		await changeDiffViewHandler(ChangeDiffViewCommand(payload), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([diffViewChanged(payload)]);
	});
});
