import { createSelector, createSlice } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { askRead } from "./ask-reads.slice";

/** The event types this slice projects; the event stream adapter subscribes to them. */
export const askAnswerNoteEventTypes = ["ask.answered", "message.deleted"] as const;

/**
 * The note an answer came with (#406, #734) and how to tell its answer message was deleted: by its id (`ask.answered`
 * names it), or, for an ask read by id (`get_ask` doesn't), by its thread and the person who answered.
 */
type AskAnswerNote =
	| { readonly note: string; readonly answerMessageId: string }
	| { readonly note: string; readonly threadId: string; readonly answeredBy: string };

type AskAnswerNotesState = Readonly<Record<string, AskAnswerNote>>;

// The notes of answered asks by ask id (#734), for the approval card to show under its status. Live from
// `ask.answered`; an answer from before the page loaded comes with its ask read by id. Deleting the answer message
// removes the note everywhere (#406), here too: an ask read by id doesn't name its answer message, so a message
// deleted in its thread by the person who answered takes the note with it rather than let it outlive its message.
const askAnswerNotesSlice = createSlice({
	name: "askAnswerNotes",
	initialState: {} as AskAnswerNotesState,
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(askRead, (state, action) => {
				const { askId, answerNote } = action.payload;
				const known = state[askId];
				// What `ask.answered` said is newer than a read, or as new: only a read fills in or forgets a read.
				if (known && "answerMessageId" in known) {
					return;
				}
				if (answerNote) {
					state[askId] = answerNote;
				} else {
					delete state[askId];
				}
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (isEventOfType(event, "ask.answered")) {
						const { ask_id, note, answer_message_id } = event.payload;
						if (note && answer_message_id) {
							state[ask_id] = { note, answerMessageId: answer_message_id };
						} else {
							delete state[ask_id];
						}
					} else if (isEventOfType(event, "message.deleted")) {
						const { message_id, thread_id, author_id } = event.payload;
						for (const [askId, known] of Object.entries(state)) {
							const gone =
								"answerMessageId" in known
									? known.answerMessageId === message_id
									: known.threadId === thread_id && known.answeredBy === author_id;
							if (gone) {
								delete state[askId];
							}
						}
					}
				}
			})
			.addCase(signedOut, () => ({}));
	},
});

export const askAnswerNotesReducer = askAnswerNotesSlice.reducer;

export interface AskAnswerNotesRootState {
	readonly askAnswerNotes: AskAnswerNotesState;
}

/** The note each answered ask came with, by ask id; an ask answered without one has no entry. */
export const selectAskAnswerNotes = createSelector(
	[(state: AskAnswerNotesRootState) => state.askAnswerNotes],
	(notes) => {
		const out: Record<string, string> = {};
		for (const [askId, known] of Object.entries(notes)) {
			out[askId] = known.note;
		}
		return out as Readonly<Record<string, string>>;
	},
);
