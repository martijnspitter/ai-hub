import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type {
	ScheduledCancellation,
	ScheduledCancellationChange,
} from "../types/scheduled-message.types";

type ScheduledCancellationsState = Readonly<Record<string, ScheduledCancellation>>;

const initialState: ScheduledCancellationsState = {};

// The cancel each Scheduled list is asking to confirm, by view scope: it erases the text everywhere and cannot be undone
// (#309). Local state: a `change_scheduled_cancellation` command.
const scheduledCancellationsSlice = createSlice({
	name: "scheduledCancellations",
	initialState,
	reducers: {
		scheduledCancellationChanged(state, action: PayloadAction<ScheduledCancellationChange>) {
			const { scope, cancellation } = action.payload;
			if (cancellation === null) {
				delete state[scope];
			} else {
				state[scope] = cancellation;
			}
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(signedOut, () => initialState)
			.addCase(viewScopeEnded, (state, action) => {
				delete state[action.payload];
			});
	},
});

export const { scheduledCancellationChanged } = scheduledCancellationsSlice.actions;
export const scheduledCancellationsReducer = scheduledCancellationsSlice.reducer;

export interface ScheduledCancellationsRootState {
	readonly scheduledCancellations: ScheduledCancellationsState;
}

export const selectScheduledCancellation = (
	state: ScheduledCancellationsRootState,
	scope: string,
): ScheduledCancellation | null => state.scheduledCancellations[scope] ?? null;
