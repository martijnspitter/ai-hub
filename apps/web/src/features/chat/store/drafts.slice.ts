import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { Draft } from "../types/chat.types";

export interface DraftChange {
	readonly scope: string;
	readonly change: Partial<Draft>;
}

type DraftsState = Readonly<Record<string, Draft>>;

const initialState: DraftsState = {};

export const emptyDraft: Draft = {
	text: "",
	caret: 0,
	active: 0,
	dismissedAt: null,
	caretAfterRender: null,
	withoutAnswer: false,
};

// What is typed into each composer, by the composer's view scope; it goes when the composer unmounts. A caret to place
// after rendering is placed once: any later change clears it.
const draftsSlice = createSlice({
	name: "drafts",
	initialState,
	reducers: {
		draftChanged(state, action: PayloadAction<DraftChange>) {
			const { scope, change } = action.payload;
			state[scope] = { ...emptyDraft, ...state[scope], caretAfterRender: null, ...change };
		},
	},
	extraReducers: (builder) => {
		builder.addCase(viewScopeEnded, (state, action) => {
			delete state[action.payload];
		});
	},
});

export const { draftChanged } = draftsSlice.actions;
export const draftsReducer = draftsSlice.reducer;

export interface DraftsRootState {
	readonly drafts: DraftsState;
}

export const selectDraft = (state: DraftsRootState, scope: string): Draft =>
	state.drafts[scope] ?? emptyDraft;
