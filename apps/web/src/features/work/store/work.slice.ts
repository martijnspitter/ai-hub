import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { WorkStatus } from "../types/work.types";
import { workEventTypes } from "./work-events";

export interface WorkState {
	/** The work in progress as last read; null before the first read. */
	readonly status: WorkStatus | null;
	/** Counts the events that change it: the hub derives the overview, so views read it again. */
	readonly changes: number;
}

const initialState: WorkState = { status: null, changes: 0 };

const eventTypes: ReadonlySet<string> = new Set(workEventTypes);

const workSlice = createSlice({
	name: "work",
	initialState,
	reducers: {
		workStatusLoaded(state, action: PayloadAction<WorkStatus>) {
			state.status = action.payload;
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

export const { workStatusLoaded } = workSlice.actions;
export const workReducer = workSlice.reducer;

export interface WorkRootState {
	readonly work: WorkState;
}

export const selectWorkStatus = (state: WorkRootState) => state.work.status;
export const selectWorkChanges = (state: WorkRootState) => state.work.changes;
