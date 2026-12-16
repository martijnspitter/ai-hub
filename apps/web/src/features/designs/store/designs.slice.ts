import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";
import type { Artifact } from "../types/design.types";

type DesignsState = Readonly<Record<string, Artifact>>;

const initialState: DesignsState = {};

// The artifacts this client has read (`get_artifact`), by id. Artifacts are immutable, so the one thing that can change
// is `withdrawnAt`: a read that finds it set wins over one that did not. (The wiring brief adds `artifact.withdrawn`.)
const designsSlice = createSlice({
	name: "designs",
	initialState,
	reducers: {
		artifactLoaded(state, action: PayloadAction<Artifact>) {
			const known = state[action.payload.id];
			return !known || known.withdrawnAt === null
				? { ...state, [action.payload.id]: action.payload }
				: state;
		},
	},
	extraReducers: (builder) => {
		builder.addCase(signedOut, () => initialState);
	},
});

export const { artifactLoaded } = designsSlice.actions;
export const designsReducer = designsSlice.reducer;

export interface DesignsRootState {
	readonly designs: DesignsState;
}

export const selectArtifacts = (state: DesignsRootState) => state.designs;
