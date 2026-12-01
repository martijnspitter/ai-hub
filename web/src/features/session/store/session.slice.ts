import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import type { Me } from "../types/session.types";

/** `unknown` until the first bootstrap answers. */
export type SessionStatus = "unknown" | "signedOut" | "signedIn";

export interface SessionState {
	readonly status: SessionStatus;
	readonly me: Me | null;
	/** Ids of the ways to sign in (`list_login_providers`), once loaded. Not event-sourced: kept on sign-out. */
	readonly providers: readonly string[] | null;
}

const initialState: SessionState = { status: "unknown", me: null, providers: null };

const sessionSlice = createSlice({
	name: "session",
	initialState,
	reducers: {
		loginProvidersReceived(state, action: PayloadAction<readonly string[]>) {
			state.providers = [...action.payload];
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(bootstrapReceived, (state, action) => {
				state.status = "signedIn";
				state.me = action.payload.me;
			})
			.addCase(signedOut, (state) => ({
				status: "signedOut",
				me: null,
				providers: state.providers,
			}));
	},
});

export const { loginProvidersReceived } = sessionSlice.actions;
export const sessionReducer = sessionSlice.reducer;

export interface SessionRootState {
	readonly session: SessionState;
}

export const selectSession = (state: SessionRootState) => state.session;
