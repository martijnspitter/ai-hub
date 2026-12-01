import { createSlice } from "@reduxjs/toolkit";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import type { Me } from "../types/session.types";

/** `unknown` until the first bootstrap answers. */
export type SessionStatus = "unknown" | "signedOut" | "signedIn";

export interface SessionState {
	readonly status: SessionStatus;
	readonly me: Me | null;
}

const initialState: SessionState = { status: "unknown", me: null };

const sessionSlice = createSlice({
	name: "session",
	initialState,
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(bootstrapReceived, (state, action) => {
				state.status = "signedIn";
				state.me = action.payload.me;
			})
			.addCase(signedOut, () => ({ status: "signedOut", me: null }));
	},
});

export const sessionReducer = sessionSlice.reducer;

export interface SessionRootState {
	readonly session: SessionState;
}

export const selectSession = (state: SessionRootState) => state.session;
