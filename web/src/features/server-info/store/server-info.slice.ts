import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import type { ServerInfo } from "../types/server-info.types";

export interface ServerInfoState {
	readonly info: ServerInfo | null;
}

const initialState: ServerInfoState = { info: null };

// Server info is configuration, not event-sourced state, so the read result itself is stored.
const serverInfoSlice = createSlice({
	name: "serverInfo",
	initialState,
	reducers: {
		serverInfoReceived(state, action: PayloadAction<ServerInfo>) {
			state.info = action.payload;
		},
	},
});

export const { serverInfoReceived } = serverInfoSlice.actions;
export const serverInfoReducer = serverInfoSlice.reducer;

export interface ServerInfoRootState {
	readonly serverInfo: ServerInfoState;
}

export const selectServerInfo = (state: ServerInfoRootState) => state.serverInfo.info;
