import { configureStore, type StateFromReducersMapObject } from "@reduxjs/toolkit";
import { actionContextReducer } from "@/core/store/action-context.slice";
import { appViewReducer } from "@/core/store/app-view.slice";
import { layoutReducer } from "@/core/store/layout.slice";
import { noticesReducer } from "@/core/store/notices.slice";
import { requestsReducer } from "@/core/store/requests.slice";
import { selectionReducer } from "@/core/store/selection.slice";
import { servicesReducer } from "@/core/store/services.slice";
import { syncReducer } from "@/core/store/sync.slice";
import { uiPrefsReducer } from "@/core/store/ui-prefs.slice";
import { type FeatureReducers, featureReducers } from "./features";

/** The slices core owns; every feature's own come from `features.ts`. */
const coreReducers = {
	sync: syncReducer,
	services: servicesReducer,
	appView: appViewReducer,
	notices: noticesReducer,
	requests: requestsReducer,
	actionContext: actionContextReducer,
	selection: selectionReducer,
	uiPrefs: uiPrefsReducer,
	layout: layoutReducer,
};

/**
 * Selectors take a slice-local root state (`ServerInfoRootState`, …); `RootState` is every slice of `coreReducers` and
 * of the features' `reducers`, so a selector asking for a slice no one registered fails to compile.
 */
export type RootState = StateFromReducersMapObject<typeof coreReducers> &
	StateFromReducersMapObject<FeatureReducers>;

export function createAppStore() {
	return configureStore<RootState>({
		reducer: { ...coreReducers, ...featureReducers() },
	});
}

export type AppStore = ReturnType<typeof createAppStore>;
