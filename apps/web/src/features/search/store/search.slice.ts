import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { SearchContext, SearchHit, SearchResults } from "../types/search.types";

interface SearchState {
	/** What each view scope read of a search. */
	readonly results: Record<string, SearchResults>;
	/** What each view scope read around the hit its detail pane shows. */
	readonly contexts: Record<string, SearchContext>;
}

const initialState: SearchState = { results: {}, contexts: {} };

export interface SearchLoaded {
	readonly scope: string;
	readonly query: string;
	readonly hits: SearchHit[];
	readonly nextCursor: string | null;
	/** A further page of the same query: its hits join the ones read. */
	readonly append: boolean;
}

// A search is not an event projection: the hub answers it from its index and nothing in the event log changes it. The
// answer is kept per view scope (a snapshot, like server info) and goes when the view does.
const searchSlice = createSlice({
	name: "search",
	initialState,
	reducers: {
		searchLoaded(state, action: PayloadAction<SearchLoaded>) {
			const { scope, query, hits, nextCursor, append } = action.payload;
			const before = state.results[scope];
			if (append && before?.query === query) {
				const known = new Set(before.hits.map((hit) => hit.threadId));
				state.results[scope] = {
					query,
					hits: [...before.hits, ...hits.filter((hit) => !known.has(hit.threadId))],
					nextCursor,
				};
			} else {
				state.results[scope] = { query, hits, nextCursor };
			}
		},
		searchContextLoaded(state, action: PayloadAction<{ scope: string; context: SearchContext }>) {
			state.contexts[action.payload.scope] = action.payload.context;
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(signedOut, () => initialState)
			.addCase(viewScopeEnded, (state, action) => {
				delete state.results[action.payload];
				delete state.contexts[action.payload];
			});
	},
});

export const { searchLoaded, searchContextLoaded } = searchSlice.actions;
export const searchReducer = searchSlice.reducer;

export interface SearchRootState {
	readonly search: SearchState;
}

export const selectSearchResults = (state: SearchRootState, scope: string) =>
	state.search.results[scope] ?? null;
export const selectSearchContext = (state: SearchRootState, scope: string) =>
	state.search.contexts[scope] ?? null;
