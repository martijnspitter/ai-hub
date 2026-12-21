import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import type { ComparisonFailure } from "../../types/diff-comparison.types";
import {
	diffComparisonChanged,
	diffComparisonsReducer,
	selectDiffComparison,
} from "../diff-comparisons.slice";

const failure: ComparisonFailure = {
	from: "art_1",
	code: "comparison_history_rewritten",
	title: "History was rewritten",
	hint: "Open the later version whole.",
};
const select = (state: ReturnType<typeof diffComparisonsReducer>, id = "art_2") =>
	selectDiffComparison({ diffComparisons: state }, id);

describe("diff comparisons slice (#849)", () => {
	it("is closed and without a problem until something happens", () => {
		expect(select(diffComparisonsReducer(undefined, { type: "x" }))).toEqual({
			open: false,
			failure: null,
		});
	});

	it("opens and closes the picker of one diff", () => {
		let state = diffComparisonsReducer(
			undefined,
			diffComparisonChanged({ diffId: "art_2", change: { kind: "open", open: true } }),
		);
		expect(select(state).open).toBe(true);
		expect(select(state, "art_3").open).toBe(false);
		state = diffComparisonsReducer(
			state,
			diffComparisonChanged({ diffId: "art_2", change: { kind: "open", open: false } }),
		);
		expect(select(state).open).toBe(false);
	});

	it("keeps the hub's refusal, closing the picker, until the next attempt", () => {
		let state = diffComparisonsReducer(
			undefined,
			diffComparisonChanged({ diffId: "art_2", change: { kind: "open", open: true } }),
		);
		state = diffComparisonsReducer(
			state,
			diffComparisonChanged({ diffId: "art_2", change: { kind: "failed", failure } }),
		);
		expect(select(state)).toEqual({ open: false, failure });
		state = diffComparisonsReducer(
			state,
			diffComparisonChanged({ diffId: "art_2", change: { kind: "attempt" } }),
		);
		expect(select(state)).toEqual({ open: false, failure: null });
	});

	it("forgets a diff when its view goes away, and everything on sign-out", () => {
		let state = diffComparisonsReducer(
			undefined,
			diffComparisonChanged({ diffId: "art_2", change: { kind: "failed", failure } }),
		);
		state = diffComparisonsReducer(
			state,
			diffComparisonChanged({ diffId: "art_2", change: { kind: "reset" } }),
		);
		expect(state).toEqual({});
		state = diffComparisonsReducer(
			state,
			diffComparisonChanged({ diffId: "art_2", change: { kind: "failed", failure } }),
		);
		expect(diffComparisonsReducer(state, signedOut())).toEqual({});
	});
});
