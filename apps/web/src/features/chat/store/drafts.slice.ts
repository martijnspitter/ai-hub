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
		// "Add someone": an `@` at the end of the draft (after a space, when the text doesn't end in one) with the caret
		// after it, so the composer suggests people and agents.
		mentionStarted(state, action: PayloadAction<{ readonly scope: string }>) {
			const { scope } = action.payload;
			const before = { ...emptyDraft, ...state[scope] };
			const text = `${before.text}${before.text === "" || /\s$/.test(before.text) ? "" : " "}@`;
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

export const { draftChanged, mentionStarted } = draftsSlice.actions;
export const draftsReducer = draftsSlice.reducer;

export interface DraftsRootState {
	readonly drafts: DraftsState;
}

export const selectDraft = (state: DraftsRootState, scope: string): Draft =>
	state.drafts[scope] ?? emptyDraft;
