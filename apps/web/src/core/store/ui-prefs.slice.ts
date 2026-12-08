import { createAction, createSlice } from "@reduxjs/toolkit";
import type { UiPrefs } from "../types/ui-prefs.types";

/** The sidebar's preferences of this browser were read or changed. */
export const uiPrefsChanged = createAction<UiPrefs>("uiPrefs/changed");

const initialState: UiPrefs = { starred: [], folded: [], unfolded: [] };

// A preference of this browser, not data of the account: signing out keeps it.
const uiPrefsSlice = createSlice({
	name: "uiPrefs",
	initialState,
	reducers: {},
	extraReducers: (builder) => {
		builder.addCase(uiPrefsChanged, (_state, action) => action.payload);
	},
});

export const uiPrefsReducer = uiPrefsSlice.reducer;

export interface UiPrefsRootState {
	readonly uiPrefs: UiPrefs;
}

export const selectUiPrefs = (state: UiPrefsRootState): UiPrefs => state.uiPrefs;
