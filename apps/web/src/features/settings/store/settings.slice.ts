import { createAction, createSlice } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";

/** Settings was opened from `returnTo`, a page outside Settings: "Back to app" and `Esc` lead there again. */
export const settingsEntered = createAction<{ readonly returnTo: string }>("settings/entered");

interface SettingsState {
	readonly returnTo: string | null;
}

const initialState: SettingsState = { returnTo: null };

// Where you were is only worth keeping for this visit, so it isn't stored in the browser.
const settingsSlice = createSlice({
	name: "settings",
	initialState,
	reducers: {},
	extraReducers: (builder) => {
		builder.addCase(settingsEntered, (state, action) => {
			state.returnTo = action.payload.returnTo;
		});
		builder.addCase(signedOut, () => initialState);
	},
});

export const settingsReducer = settingsSlice.reducer;

export interface SettingsRootState {
	readonly settings: ReturnType<typeof settingsReducer>;
}

export const selectSettingsReturnTo = (state: SettingsRootState): string | null =>
	state.settings.returnTo;
