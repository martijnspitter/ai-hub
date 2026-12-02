import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { DevLoginInput } from "../types/session.types";

export interface DevLoginChange {
	readonly scope: string;
	readonly change: Partial<DevLoginInput>;
}

type DevLoginState = Readonly<Record<string, DevLoginInput>>;

const initialState: DevLoginState = {};

const emptyForm: DevLoginInput = { email: "", displayName: "" };

// What is typed into a dev login form, by the form's view scope; it goes when the form unmounts.
const devLoginSlice = createSlice({
	name: "devLogin",
	initialState,
	reducers: {
		devLoginChanged(state, action: PayloadAction<DevLoginChange>) {
			const { scope, change } = action.payload;
			state[scope] = { ...emptyForm, ...state[scope], ...change };
		},
	},
	extraReducers: (builder) => {
		builder.addCase(viewScopeEnded, (state, action) => {
			delete state[action.payload];
		});
	},
});

export const { devLoginChanged } = devLoginSlice.actions;
export const devLoginReducer = devLoginSlice.reducer;

export interface DevLoginRootState {
	readonly devLogin: DevLoginState;
}

export const selectDevLogin = (state: DevLoginRootState, scope: string): DevLoginInput =>
	state.devLogin[scope] ?? emptyForm;
