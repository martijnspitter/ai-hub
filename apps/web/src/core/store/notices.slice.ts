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

/** The most toasts on screen at once: the oldest give way, so a burst of failures never fills the page. */
export const maxNotices = 3;

const initialState: NoticesState = { items: [] };

const noticesSlice = createSlice({
	name: "notices",
	initialState,
	reducers: {
		noticeRaised: {
			reducer(state, action: PayloadAction<Notice>) {
				state.items = [...state.items, action.payload].slice(-maxNotices);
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
