import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { Onboarding } from "../types/onboarding.types";
import { onboardingEventTypes } from "./onboarding-events";

export interface OnboardingState {
	/** The checklist as the hub last said it, or null before the first read. */
	readonly onboarding: Onboarding | null;
	/** Counts the events that can change it: when it moves, views that show the checklist read it again. */
	readonly changes: number;
}

const initialState: OnboardingState = { onboarding: null, changes: 0 };

const eventTypes: ReadonlySet<string> = new Set(onboardingEventTypes);

// The checklist is derived by the hub (a read model of events other modules write), so the client doesn't predict it:
// get_onboarding seeds it, and an event that can change it only says "read it again".
const onboardingSlice = createSlice({
	name: "onboarding",
	initialState,
	reducers: {
		onboardingLoaded(state, action: PayloadAction<Onboarding>) {
			state.onboarding = action.payload;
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

export const { onboardingLoaded } = onboardingSlice.actions;
export const onboardingReducer = onboardingSlice.reducer;

export interface OnboardingRootState {
	readonly onboarding: OnboardingState;
}

export const selectOnboarding = (state: OnboardingRootState) => state.onboarding.onboarding;
export const selectOnboardingChanges = (state: OnboardingRootState) => state.onboarding.changes;
