import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import {
	emptyScheduleDraft,
	type ScheduleDraft,
	type ScheduleDraftChange,
} from "../types/scheduled-message.types";

type ScheduleDraftsState = Readonly<Record<string, ScheduleDraft>>;

const initialState: ScheduleDraftsState = {};

// What is chosen in each time picker, by the view scope that owns it (a composer, the Scheduled list); it goes when the
// view does. Local state: a `change_schedule_draft` command.
const scheduleDraftsSlice = createSlice({
	name: "scheduleDrafts",
	initialState,
	reducers: {
		scheduleDraftChanged(state, action: PayloadAction<ScheduleDraftChange>) {
			const { scope, change } = action.payload;
			state[scope] = { ...emptyScheduleDraft, ...state[scope], ...change };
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

export const { scheduleDraftChanged } = scheduleDraftsSlice.actions;
export const scheduleDraftsReducer = scheduleDraftsSlice.reducer;

export interface ScheduleDraftsRootState {
	readonly scheduleDrafts: ScheduleDraftsState;
}

export const selectScheduleDraft = (state: ScheduleDraftsRootState, scope: string): ScheduleDraft =>
	state.scheduleDrafts[scope] ?? emptyScheduleDraft;
