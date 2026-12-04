import { createSlice, type PayloadAction } from "@reduxjs/toolkit";

/** Whether the person is looking at the app: the tab is visible and the window has focus. */
export interface AppViewState {
	readonly inView: boolean;
}

const initialState: AppViewState = { inView: true };

const appViewSlice = createSlice({
	name: "appView",
	initialState,
	reducers: {
		appViewChanged(state, action: PayloadAction<boolean>) {
			state.inView = action.payload;
		},
	},
});

export const { appViewChanged } = appViewSlice.actions;
export const appViewReducer = appViewSlice.reducer;

export interface AppViewRootState {
	readonly appView: AppViewState;
}

export const selectAppInView = (state: AppViewRootState) => state.appView.inView;
