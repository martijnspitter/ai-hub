import { createAction, createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";

export interface AddressedChange {
	readonly conversationId: string;
	readonly handles: readonly string[];
}

type AddressedState = Record<string, string[]>;

/** A conversation was opened through these agents' handles: its messages are for them until the chip is removed. */
export const addressedOpened = createAction<AddressedChange>("addressed/opened");

/** The handles kept for the tab came back after a reload. They never replace what is known already. */
export const addressedRestored = createAction<AddressedChange>("addressed/restored");

// Who the messages of each direct conversation are for, by conversation id: the agents it was opened through. A
// conversation without an entry was never opened that way; an empty entry is one whose chip was removed.
const addressedSlice = createSlice({
	name: "addressed",
	initialState: {} as AddressedState,
	reducers: {
		addressedChanged(state, action: PayloadAction<AddressedChange>) {
			state[action.payload.conversationId] = [...action.payload.handles];
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(addressedOpened, (state, action) => {
				state[action.payload.conversationId] = [...action.payload.handles];
			})
			.addCase(addressedRestored, (state, action) => {
				state[action.payload.conversationId] ??= [...action.payload.handles];
			})
			.addCase(signedOut, () => ({}));
	},
});

export const { addressedChanged } = addressedSlice.actions;
export const addressedReducer = addressedSlice.reducer;

export interface AddressedRootState {
	readonly addressed: AddressedState;
}

export const selectAddressed = (
	state: AddressedRootState,
	conversationId: string,
): readonly string[] | undefined => state.addressed[conversationId];
