import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";
import type { DiffReadFailure, DiffRecord } from "../types/diff.types";

interface DiffsState {
	/** The diffs this client has read, by id. A diff never changes, so a read replaces nothing that matters. */
	readonly byId: Readonly<Record<string, DiffRecord>>;
	/** The problem code of the last refused read of a diff, by id. */
	readonly failures: Readonly<Record<string, string>>;
}

const initialState: DiffsState = { byId: {}, failures: {} };

// The diffs this client has read (ADR-0036: immutable, versioned by supersession). When the hub's events are wired
// (`artifact.posted` with `supersedes`), a chain grows here the way the designs' does.
const diffsSlice = createSlice({
	name: "diffs",
	initialState,
	reducers: {
		diffLoaded(state, action: PayloadAction<DiffRecord>) {
			const record = action.payload;
			const { [record.document.id]: _failed, ...failures } = state.failures;
			return { byId: { ...state.byId, [record.document.id]: record }, failures };
		},
		diffReadFailed(state, action: PayloadAction<DiffReadFailure>) {
			state.failures[action.payload.id] = action.payload.code;
		},
	},
	extraReducers: (builder) => {
		builder.addCase(signedOut, () => initialState);
	},
});

export const { diffLoaded, diffReadFailed } = diffsSlice.actions;
export const diffsReducer = diffsSlice.reducer;

export interface DiffsRootState {
	readonly diffs: DiffsState;
}

export const selectDiffs = (state: DiffsRootState) => state.diffs.byId;
export const selectDiffFailures = (state: DiffsRootState) => state.diffs.failures;
