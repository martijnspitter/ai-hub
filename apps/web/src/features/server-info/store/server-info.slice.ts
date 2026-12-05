import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import type { ServerInfo } from "../types/server-info.types";

export interface ServerInfoState {
	/** What the hub said last. */
	readonly info: ServerInfo | null;
	/** What the hub said when this page loaded: the build the page runs. Never replaced by a later read. */
	readonly loaded: ServerInfo | null;
}

const initialState: ServerInfoState = { info: null, loaded: null };

// Server info is configuration, not event-sourced state, so the read result itself is stored.
const serverInfoSlice = createSlice({
	name: "serverInfo",
	initialState,
	reducers: {
		serverInfoReceived(state, action: PayloadAction<ServerInfo>) {
			state.info = action.payload;
			state.loaded ??= action.payload;
		},
	},
});

export const { serverInfoReceived } = serverInfoSlice.actions;
export const serverInfoReducer = serverInfoSlice.reducer;

export interface ServerInfoRootState {
	readonly serverInfo: ServerInfoState;
}

export const selectLoadedServerInfo = (state: ServerInfoRootState) => state.serverInfo.loaded;
export const selectServerInfo = (state: ServerInfoRootState) => state.serverInfo.info;
