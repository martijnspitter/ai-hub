import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { Draft } from "../types/composer.types";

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
	before: "",
	atStart: true,
	active: 0,
	dismissedAt: null,
	withoutAnswer: false,
};

/**
 * Where the caret is for a text it was put at the end of (a draft brought back, text appended): the last line before it,
 * which is what the editor will say (`onCaretText`) once it shows the text. The editor corrects it, since a block is
 * not always a line.
 */
export function caretAtEnd(text: string): Pick<Draft, "before" | "atStart"> {
	const from = text.lastIndexOf("\n") + 1;
	return { before: text.slice(from), atStart: from === 0 };
}

// What is typed into each composer, by the composer's view scope; it goes when the composer unmounts.
const draftsSlice = createSlice({
	name: "drafts",
	initialState,
	reducers: {
		draftChanged(state, action: PayloadAction<DraftChange>) {
			const { scope, change } = action.payload;
			state[scope] = { ...emptyDraft, ...state[scope], ...change };
		},
		// Text at the end of the draft, after `separator` when it has text: "Add someone"'s `@` (so the composer suggests
		// people and agents), or a quote of a command result's element (#752). The caller puts the caret after it.
		textAppended(state, action: PayloadAction<DraftAppend>) {
			const { scope, text: added, separator } = action.payload;
			const before = { ...emptyDraft, ...state[scope] };
			const text =
				before.text.trimEnd() === "" ? added : `${before.text.trimEnd()}${separator}${added}`;
			state[scope] = {
				...before,
				text,
				...caretAtEnd(text),
				active: 0,
				dismissedAt: null,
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
