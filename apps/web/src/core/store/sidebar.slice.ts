import { createAction, createSlice } from "@reduxjs/toolkit";
import type { SidebarPrefs } from "../types/sidebar.types";

/** The sidebar's preferences of this browser were read or changed. */
export const sidebarPrefsChanged = createAction<SidebarPrefs>("sidebar/prefsChanged");

const initialState: SidebarPrefs = { starred: [], folded: [] };

// A preference of this browser, not data of the account: signing out keeps it.
const sidebarSlice = createSlice({
	name: "sidebar",
	initialState,
	reducers: {},
	extraReducers: (builder) => {
		builder.addCase(sidebarPrefsChanged, (_state, action) => action.payload);
	},
});

export const sidebarReducer = sidebarSlice.reducer;

export interface SidebarRootState {
	readonly sidebar: SidebarPrefs;
}

export const selectSidebarPrefs = (state: SidebarRootState): SidebarPrefs => state.sidebar;
