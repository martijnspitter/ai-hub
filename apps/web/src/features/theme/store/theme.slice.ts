import { createAction, createSlice } from "@reduxjs/toolkit";
import type { ThemePreference } from "../types/theme.types";

/** The theme preference was read or changed on this browser. */
export const themeChanged = createAction<ThemePreference>("theme/themeChanged");

interface ThemeState {
	readonly preference: ThemePreference;
}

const initialState: ThemeState = { preference: "system" };

// A preference of this browser, not data of the account: signing out keeps it (the login screen is themed too).
const themeSlice = createSlice({
	name: "theme",
	initialState,
	reducers: {},
	extraReducers: (builder) => {
		builder.addCase(themeChanged, (state, action) => {
			state.preference = action.payload;
		});
	},
});

export const themeReducer = themeSlice.reducer;

export interface ThemeRootState {
	readonly theme: ReturnType<typeof themeReducer>;
}

export const selectThemePreference = (state: ThemeRootState): ThemePreference =>
	state.theme.preference;
