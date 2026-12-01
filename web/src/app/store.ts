import { configureStore } from "@reduxjs/toolkit";
import { type NoticesRootState, noticesReducer } from "@/core/store/notices.slice";
import { type SyncRootState, syncReducer } from "@/core/store/sync.slice";
import { type ChannelsRootState, channelsReducer } from "@/features/channels";
import { type ServerInfoRootState, serverInfoReducer } from "@/features/server-info";

/**
 * Selectors take a slice-local root state (`ServerInfoRootState`, …). Naming them all here makes the store fail to
 * compile when a feature's reducer is missing.
 */
export type RootState = SyncRootState & NoticesRootState & ServerInfoRootState & ChannelsRootState;

export function createAppStore() {
	return configureStore<RootState>({
		reducer: {
			sync: syncReducer,
			notices: noticesReducer,
			serverInfo: serverInfoReducer,
			channels: channelsReducer,
		},
	});
}

export type AppStore = ReturnType<typeof createAppStore>;
