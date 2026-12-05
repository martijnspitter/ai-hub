import { createAction, createSlice } from "@reduxjs/toolkit";
import type { PickerId } from "../types/sidebar.types";
import { signedOut } from "./session";

/** The sidebar's picker that is open changed (`null`: none). */
export const pickerChanged = createAction<PickerId | null>("picker/changed");

interface PickerState {
	readonly open: PickerId | null;
}

const initialState: PickerState = { open: null };

// Which dialog behind the sidebar's "New" and "+" is open: one at a time, closed by signing out.
const pickerSlice = createSlice({
	name: "picker",
	initialState,
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(pickerChanged, (_state, action) => ({ open: action.payload }))
			.addCase(signedOut, () => initialState);
	},
});

export const pickerReducer = pickerSlice.reducer;

export interface PickerRootState {
	readonly picker: PickerState;
}

export const selectOpenPicker = (state: PickerRootState): PickerId | null => state.picker.open;
