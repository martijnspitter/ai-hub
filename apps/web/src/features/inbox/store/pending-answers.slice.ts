import { createAction, createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { AskClosedPayload } from "../types/inbox.types";
import { ASK_ANSWERED, ASK_CANCELLED, ASK_EXPIRED } from "./inbox-events";

/** An answer the person gave that has not reached the hub yet: it waits for its undo window, then it is sent. */
export interface PendingAnswer {
	/** The inbox item it was given from, or null from an approval card. */
	readonly itemId: string | null;
	readonly askId: string;
	readonly answer: string;
	/** `waiting`: Undo still cancels it. `sending`: the request is on its way; the card changes with the event. */
	readonly status: "waiting" | "sending";
}

/** An answer was given and waits for its undo window. */
export const answerQueued = createAction<Omit<PendingAnswer, "status">>("inbox/answerQueued");

/** Undo (or a failed send): the answer is gone and the ask can be answered again. `askId` null: nothing waits. */
export const answerDiscarded = createAction<string | null>("inbox/answerDiscarded");

/** The answer's request is on its way (`answer_ask`); optimistic: its inbox item leaves the list. */
export const askAnswering = createAction<{
	readonly itemId: string | null;
	readonly askId: string;
}>("inbox/askAnswering");

type PendingAnswersState = Readonly<Record<string, PendingAnswer>>;

const closedEvents: readonly string[] = [ASK_ANSWERED, ASK_EXPIRED, ASK_CANCELLED];

const pendingAnswersSlice = createSlice({
	name: "pendingAnswers",
	initialState: {} as PendingAnswersState,
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(answerQueued, (state, action: PayloadAction<Omit<PendingAnswer, "status">>) => {
				state[action.payload.askId] = { ...action.payload, status: "waiting" };
			})
			.addCase(answerDiscarded, (state, action) => {
				if (action.payload !== null) {
					delete state[action.payload];
				}
			})
			.addCase(askAnswering, (state, action) => {
				const pending = state[action.payload.askId];
				if (pending) {
					state[action.payload.askId] = { ...pending, status: "sending" };
				}
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (closedEvents.includes(event.type)) {
						delete state[(event.payload as unknown as AskClosedPayload).ask_id];
					}
				}
			})
			.addCase(signedOut, () => ({}));
	},
});

export const pendingAnswersReducer = pendingAnswersSlice.reducer;

export interface PendingAnswersRootState {
	readonly pendingAnswers: PendingAnswersState;
}

export const selectPendingAnswers = (state: PendingAnswersRootState): PendingAnswersState =>
	state.pendingAnswers;
