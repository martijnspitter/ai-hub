import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { Draft } from "../types/chat.types";

export interface DraftChange {
	readonly scope: string;
	readonly change: Partial<Draft>;
}

export interface DraftAppend {
	readonly scope: string;
	readonly text: string;
	readonly separator: string;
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
	repo: "",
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
		// Text at the end of the draft, after `separator` when it has text, the caret after it: "Add someone"'s `@` (so the
		// composer suggests people and agents), or a quote of a command result's element (#752).
		textAppended(state, action: PayloadAction<DraftAppend>) {
			const { scope, text: added, separator } = action.payload;
			const before = { ...emptyDraft, ...state[scope] };
			const text =
				before.text.trimEnd() === "" ? added : `${before.text.trimEnd()}${separator}${added}`;
			state[scope] = {
				...before,
				text,
				caret: text.length,
				active: 0,
				dismissedAt: null,
				caretAfterRender: text.length,
			};
		},
	},
	extraReducers: (builder) => {
		builder.addCase(viewScopeEnded, (state, action) => {
			delete state[action.payload];
		});
	},
});

export const { draftChanged, textAppended } = draftsSlice.actions;
export const draftsReducer = draftsSlice.reducer;

export interface DraftsRootState {
	readonly drafts: DraftsState;
}

export const selectDraft = (state: DraftsRootState, scope: string): Draft =>
	state.drafts[scope] ?? emptyDraft;
