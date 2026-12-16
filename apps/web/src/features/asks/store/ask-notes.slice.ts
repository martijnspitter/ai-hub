import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { AskNoteDraft } from "../types/ask.types";
import { answerQueued, askAnswering } from "./pending-answers.slice";

export interface AskNoteChange {
	readonly askId: string;
	readonly change: Partial<AskNoteDraft>;
}

type AskNotesState = Readonly<Record<string, AskNoteDraft>>;

// The note typed for each ask (#406), by ask id. It leaves with the answer: queued or sent, the note travels in it, and
// an undo takes it back with it.
const askNotesSlice = createSlice({
	name: "askNotes",
	initialState: {} as AskNotesState,
	reducers: {
		askNoteChanged(state, action: PayloadAction<AskNoteChange>) {
			const { askId, change } = action.payload;
			state[askId] = { open: false, text: "", ...state[askId], ...change };
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(answerQueued, (state, action) => void delete state[action.payload.askId])
			.addCase(askAnswering, (state, action) => void delete state[action.payload.askId])
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (
						isEventOfType(event, "ask.answered") ||
						isEventOfType(event, "ask.expired") ||
						isEventOfType(event, "ask.cancelled")
					) {
						delete state[event.payload.ask_id];
					}
				}
			})
			.addCase(signedOut, () => ({}));
	},
});

export const { askNoteChanged } = askNotesSlice.actions;
export const askNotesReducer = askNotesSlice.reducer;

export interface AskNotesRootState {
	readonly askNotes: AskNotesState;
}
