import { createSlice, nanoid, type PayloadAction } from "@reduxjs/toolkit";
import type { CommandFailure } from "../commands/command";

/** A user-visible notice about a failed command, raised by the problem middleware. */
export interface Notice {
	readonly id: string;
	readonly failure: CommandFailure;
}

export interface NoticesState {
	readonly items: readonly Notice[];
}

const initialState: NoticesState = { items: [] };

const noticesSlice = createSlice({
	name: "notices",
	initialState,
	reducers: {
		noticeRaised: {
			reducer(state, action: PayloadAction<Notice>) {
				state.items.push(action.payload);
			},
			prepare(failure: CommandFailure) {
				return { payload: { id: nanoid(), failure } };
			},
		},
		noticeDismissed(state, action: PayloadAction<string>) {
			state.items = state.items.filter((notice) => notice.id !== action.payload);
		},
	},
});

export const { noticeRaised, noticeDismissed } = noticesSlice.actions;
export const noticesReducer = noticesSlice.reducer;

export interface NoticesRootState {
	readonly notices: NoticesState;
}

export const selectNotices = (state: NoticesRootState) => state.notices.items;
