import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";

export interface AskContextChange {
	readonly askId: string;
	/** Whether the ask's context is open (#621). */
	readonly expanded: boolean;
}

type AskContextsState = Readonly<Record<string, true>>;

// The asks whose context is open (#621), by ask id: the card shows it inline, or as a sheet on a phone. A card whose
// answer is on its way shows it folded (its mapper), so answering from the sheet closes it.
const askContextsSlice = createSlice({
	name: "askContexts",
	initialState: {} as AskContextsState,
	reducers: {
		askContextChanged(state, action: PayloadAction<AskContextChange>) {
			const { askId, expanded } = action.payload;
			if (expanded) {
				state[askId] = true;
			} else {
				delete state[askId];
			}
		},
	},
	extraReducers: (builder) => {
		builder.addCase(signedOut, () => ({}));
	},
});

export const { askContextChanged } = askContextsSlice.actions;
export const askContextsReducer = askContextsSlice.reducer;

export interface AskContextsRootState {
	readonly askContexts: AskContextsState;
}
