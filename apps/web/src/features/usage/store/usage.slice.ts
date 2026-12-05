import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { Usage } from "../types/usage.types";
import { usageEventTypes } from "./usage-events";

export interface UsageState {
	/** What your agent used, as last read; null before the first read. */
	readonly usage: Usage | null;
	/** Counts the events that change it: the hub sums the usage, so views read it again. */
	readonly changes: number;
}

const initialState: UsageState = { usage: null, changes: 0 };

const eventTypes: ReadonlySet<string> = new Set(usageEventTypes);

const usageSlice = createSlice({
	name: "usage",
	initialState,
	reducers: {
		usageLoaded(state, action: PayloadAction<Usage>) {
			state.usage = action.payload;
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(signedOut, () => initialState)
			.addCase(eventsReceived, (state, action) => {
				if (action.payload.some((event) => eventTypes.has(event.type))) {
					state.changes += 1;
				}
			});
	},
});

export const { usageLoaded } = usageSlice.actions;
export const usageReducer = usageSlice.reducer;

export interface UsageRootState {
	readonly usage: UsageState;
}

export const selectUsage = (state: UsageRootState) => state.usage.usage;
export const selectUsageChanges = (state: UsageRootState) => state.usage.changes;
