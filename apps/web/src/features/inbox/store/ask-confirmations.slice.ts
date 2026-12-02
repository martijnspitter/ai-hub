import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { AskConfirmation } from "../types/inbox.types";

export interface AskConfirmationChange {
	readonly scope: string;
	/** null: nothing waits for confirmation any more (confirmed or cancelled). */
	readonly confirmation: AskConfirmation | null;
}

type AskConfirmationsState = Readonly<Record<string, AskConfirmation>>;

const initialState: AskConfirmationsState = {};

// The answer waiting for its confirmation in a view (the inbox, a chat), by view scope; it goes when the view unmounts.
const askConfirmationsSlice = createSlice({
	name: "askConfirmations",
	initialState,
	reducers: {
		askConfirmationChanged(state, action: PayloadAction<AskConfirmationChange>) {
			const { scope, confirmation } = action.payload;
			if (confirmation) {
				state[scope] = confirmation;
			} else {
				delete state[scope];
			}
		},
	},
	extraReducers: (builder) => {
		builder.addCase(viewScopeEnded, (state, action) => {
			delete state[action.payload];
		});
	},
});

export const { askConfirmationChanged } = askConfirmationsSlice.actions;
export const askConfirmationsReducer = askConfirmationsSlice.reducer;

export interface AskConfirmationsRootState {
	readonly askConfirmations: AskConfirmationsState;
}

export const selectAskConfirmation = (
	state: AskConfirmationsRootState,
	scope: string,
): AskConfirmation | null => state.askConfirmations[scope] ?? null;
