import { createAction, createSelector, createSlice } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";
import type { AskDetails, AskRead } from "../types/ask.types";

/** `get_ask` answered: what the ask carries (null: nothing, or an ask you may not read), and its answer's note. */
export const askRead = createAction<AskRead & { readonly askId: string }>("asks/askRead");

type AskReadsState = Readonly<Record<string, AskDetails | null>>;

// The asks read by id (#621), for the cards the inbox doesn't have an ask for: a deep link into a thread, an ask already
// answered, an ask you may see without being asked. An entry means "read once"; the inbox's own asks stay the inbox's.
const askReadsSlice = createSlice({
	name: "askReads",
	initialState: {} as AskReadsState,
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(askRead, (state, action) => {
				state[action.payload.askId] = action.payload.details;
			})
			.addCase(signedOut, () => ({}));
	},
});

export const askReadsReducer = askReadsSlice.reducer;

export interface AskReadsRootState {
	readonly askReads: AskReadsState;
}

export const selectAskReads = (state: AskReadsRootState) => state.askReads;

/** The asks read that carry something, by ask id. */
export const selectReadAskDetails = createSelector([selectAskReads], (reads) => {
	const out: Record<string, AskDetails> = {};
	for (const [id, details] of Object.entries(reads)) {
		if (details) {
			out[id] = details;
		}
	}
	return out as Readonly<Record<string, AskDetails>>;
});
