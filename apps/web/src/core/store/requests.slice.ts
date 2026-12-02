import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { viewScopeEnded } from "./view-scope";

/** Where a request a view started stands: on its way, answered, or refused (a notice says why). */
export type RequestStatus = "pending" | "done" | "failed";

export interface RequestRun {
	readonly scope: string;
	/** Which request of the scope, e.g. `space` or `signIn`. */
	readonly name: string;
	/** Tells this run from an older one of the same request, whose answer no longer counts. */
	readonly run: string;
}

interface RequestEntry {
	readonly status: RequestStatus;
	readonly run: string;
}

type RequestsState = Readonly<Record<string, Readonly<Record<string, RequestEntry>>>>;

const initialState: RequestsState = {};

// The status of the requests a view started, by view scope and name. Only the latest run of a request settles it; a
// scope's requests go when its view unmounts.
const requestsSlice = createSlice({
	name: "requests",
	initialState,
	reducers: {
		requestStarted(state, action: PayloadAction<RequestRun>) {
			const { scope, name, run } = action.payload;
			state[scope] = { ...state[scope], [name]: { status: "pending", run } };
		},
		requestSettled(state, action: PayloadAction<RequestRun & { readonly ok: boolean }>) {
			const { scope, name, run, ok } = action.payload;
			const requests = state[scope];
			if (requests?.[name]?.run === run) {
				requests[name] = { status: ok ? "done" : "failed", run };
			}
		},
	},
	extraReducers: (builder) => {
		builder.addCase(viewScopeEnded, (state, action) => {
			delete state[action.payload];
		});
	},
});

export const { requestStarted, requestSettled } = requestsSlice.actions;
export const requestsReducer = requestsSlice.reducer;

export interface RequestsRootState {
	readonly requests: RequestsState;
}

/** null: the request hasn't started in this scope. */
export const selectRequestStatus = (
	state: RequestsRootState,
	scope: string,
	name: string,
): RequestStatus | null => state.requests[scope]?.[name]?.status ?? null;
