import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { diffComparisonChanged } from "../../store/diff-comparisons.slice";
import {
	ChangeDiffComparisonCommand,
	changeDiffComparisonHandler,
} from "../change-diff-comparison.command";

describe("ChangeDiffComparisonCommand handler", () => {
	it("dispatches diffComparisonChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const payload = { diffId: "art_2", change: { kind: "open", open: true } } as const;

		await changeDiffComparisonHandler(ChangeDiffComparisonCommand(payload), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([diffComparisonChanged(payload)]);
	});
});
