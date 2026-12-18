import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";
import type { DiffDocument } from "@/features/diff-code";
import type { DiffReadFailure } from "../types/diff.types";

interface DiffsState {
	/** The documents this client has read (`get_artifact_content`), by artifact id. A diff never changes. */
	readonly byId: Readonly<Record<string, DiffDocument>>;
	/** The problem code of the last refused read of a diff, by id. */
	readonly failures: Readonly<Record<string, string>>;
}

const initialState: DiffsState = { byId: {}, failures: {} };

// The diff documents this client has read (ADR-0036: immutable, versioned by supersession). What is not immutable is
// the artifact around a document: its chain of versions grows with `artifact.posted` (`supersedes`) and it can be
// withdrawn. Those live in the artifacts the designs slice keeps, for every kind (`get_artifact`), and the view joins both.
const diffsSlice = createSlice({
	name: "diffs",
	initialState,
	reducers: {
		diffLoaded(
			state,
			action: PayloadAction<{ readonly id: string; readonly document: DiffDocument }>,
		) {
			const { id, document } = action.payload;
			const { [id]: _failed, ...failures } = state.failures;
			return { byId: { ...state.byId, [id]: document }, failures };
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

export const selectDiffDocuments = (state: DiffsRootState) => state.diffs.byId;
export const selectDiffFailures = (state: DiffsRootState) => state.diffs.failures;
