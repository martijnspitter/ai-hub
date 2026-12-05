import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { SearchHit, SearchResults } from "../types/search.types";

interface SearchState {
	/** What each view scope read of a search. */
	readonly results: Record<string, SearchResults>;
	/** The text of each page's search box, for the query it was typed over (the URL's), by view scope. */
	readonly drafts: Record<string, { readonly base: string; readonly text: string }>;
}

const initialState: SearchState = { results: {}, drafts: {} };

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
		searchDraftChanged(
			state,
			action: PayloadAction<{ scope: string; base: string; text: string }>,
		) {
			const { scope, base, text } = action.payload;
			state.drafts[scope] = { base, text };
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(signedOut, () => initialState)
			.addCase(viewScopeEnded, (state, action) => {
				delete state.results[action.payload];
				delete state.drafts[action.payload];
			});
	},
});

export const { searchLoaded, searchDraftChanged } = searchSlice.actions;
export const searchReducer = searchSlice.reducer;

export interface SearchRootState {
	readonly search: SearchState;
}

export const selectSearchResults = (state: SearchRootState, scope: string) =>
	state.search.results[scope] ?? null;
export const selectSearchDraft = (state: SearchRootState, scope: string) =>
	state.search.drafts[scope] ?? null;
