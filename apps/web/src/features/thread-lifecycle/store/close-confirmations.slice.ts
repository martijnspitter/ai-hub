import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { CloseConfirmation } from "../types/thread-lifecycle.types";

/** The events that end a question: the thread closed or was archived. */
export const closeConfirmationEventTypes = ["thread.closed", "thread.archived"] as const;

interface CloseConfirmationsState {
	/** The close or archive waiting for its confirmation, by thread id. */
	readonly byThread: Readonly<Record<string, CloseConfirmation>>;
	/** The thread asked about last: the one the command centre's confirmation shows. */
	readonly latest: string | null;
}

const initialState: CloseConfirmationsState = { byThread: {}, latest: null };

// What the hub refused because asks are open for you. It goes when the thread closes or is archived (the events), when
// you keep it open, and on sign-out.
const closeConfirmationsSlice = createSlice({
	name: "closeConfirmations",
	initialState,
	reducers: {
		closeConfirmationAsked(state, action: PayloadAction<CloseConfirmation>) {
			state.byThread[action.payload.threadId] = {
				...action.payload,
				asks: [...action.payload.asks],
			};
			state.latest = action.payload.threadId;
		},
		closeConfirmationDismissed(state, action: PayloadAction<string>) {
			delete state.byThread[action.payload];
			state.latest = state.latest === action.payload ? null : state.latest;
		},
		// Asked in the command centre, and shown there: from now on it is the thread's to show.
		closeConfirmationShown(state, action: PayloadAction<string>) {
			const waiting = state.byThread[action.payload];
			if (waiting) {
				state.byThread[action.payload] = { ...waiting, origin: "view" };
			}
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (isEventOfType(event, "thread.closed") || isEventOfType(event, "thread.archived")) {
						const { thread_id } = event.payload;
						// A close that went through ends the question; an archive of a closed thread still may ask.
						const waiting = state.byThread[thread_id];
						if (waiting && (waiting.intent === "close" || event.type === "thread.archived")) {
							delete state.byThread[thread_id];
							state.latest = state.latest === thread_id ? null : state.latest;
						}
					}
				}
			})
			.addCase(signedOut, () => initialState);
	},
});

export const { closeConfirmationAsked, closeConfirmationDismissed, closeConfirmationShown } =
	closeConfirmationsSlice.actions;
export const closeConfirmationsReducer = closeConfirmationsSlice.reducer;

export interface CloseConfirmationsRootState {
	readonly closeConfirmations: CloseConfirmationsState;
}

export const selectCloseConfirmation = (
	state: CloseConfirmationsRootState,
	threadId: string,
): CloseConfirmation | null => state.closeConfirmations.byThread[threadId] ?? null;

/** The confirmation the command centre shows: the thread asked about last. */
export const selectLatestCloseConfirmation = (
	state: CloseConfirmationsRootState,
): CloseConfirmation | null =>
	state.closeConfirmations.latest === null
		? null
		: (state.closeConfirmations.byThread[state.closeConfirmations.latest] ?? null);

/** Whether a confirmation was asked in the command centre and not shown there yet. */
export const selectUnshownCommandCentreConfirmation = (
	state: CloseConfirmationsRootState,
): CloseConfirmation | null => {
	const latest = selectLatestCloseConfirmation(state);
	return latest?.origin === "command-centre" ? latest : null;
};
