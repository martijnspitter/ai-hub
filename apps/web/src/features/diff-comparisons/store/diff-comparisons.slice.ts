import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";
import {
	type DiffComparisonChangePayload,
	type DiffComparisonState,
	initialDiffComparison,
} from "../types/diff-comparison.types";

type DiffComparisonsState = Readonly<Record<string, DiffComparisonState>>;

const initialState: DiffComparisonsState = {};

// What each diff on screen keeps about comparing it with an earlier version (#849), by the id of the diff on screen: whether
// the picker is open (a key opens it), and the problem the hub gave the last time, which the view says in place. It is
// gone when the view goes away or the next attempt starts. The comparison itself is a diff artifact like any other.
const diffComparisonsSlice = createSlice({
	name: "diffComparisons",
	initialState,
	reducers: {
		diffComparisonChanged(state, action: PayloadAction<DiffComparisonChangePayload>) {
			const { diffId, change } = action.payload;
			const held = state[diffId] ?? initialDiffComparison;
			if (change.kind === "reset") {
				const { [diffId]: _gone, ...rest } = state;
				return rest;
			}
			const next: DiffComparisonState =
				change.kind === "open"
					? { ...held, open: change.open }
					: change.kind === "failed"
						? { open: false, failure: change.failure }
						: { open: false, failure: null };
			return { ...state, [diffId]: next };
		},
	},
	extraReducers: (builder) => {
		builder.addCase(signedOut, () => initialState);
	},
});

export const { diffComparisonChanged } = diffComparisonsSlice.actions;
export const diffComparisonsReducer = diffComparisonsSlice.reducer;

export interface DiffComparisonsRootState {
	readonly diffComparisons: DiffComparisonsState;
}

export const selectDiffComparison = (
	state: DiffComparisonsRootState,
	diffId: string,
): DiffComparisonState => state.diffComparisons[diffId] ?? initialDiffComparison;
