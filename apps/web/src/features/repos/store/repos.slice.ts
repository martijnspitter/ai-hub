import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";

interface ReposState {
	/** The repos last read (normalised remotes, as the hub reported them); null before the first read. */
	readonly known: string[] | null;
}

const initialState: ReposState = { known: null };

// The org's repos are read, not event-sourced here, so the response is stored.
const reposSlice = createSlice({
	name: "repos",
	initialState,
	reducers: {
		knownReposLoaded(state, action: PayloadAction<string[]>) {
			state.known = action.payload;
		},
	},
	extraReducers: (builder) => {
		builder.addCase(signedOut, () => initialState);
	},
});

export const { knownReposLoaded } = reposSlice.actions;
export const reposReducer = reposSlice.reducer;

export interface ReposRootState {
	readonly repos: ReposState;
}

export const selectKnownRepos = (state: ReposRootState) => state.repos.known;
