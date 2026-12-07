import { createSlice, nanoid, type PayloadAction } from "@reduxjs/toolkit";
import type { CommandFailure } from "../commands/command";

/** A user-visible notice about a failed command, raised by the problem middleware. */
export interface Notice {
	readonly id: string;
	readonly failure: CommandFailure;
	/** `danger` for a failed command; `success` for a short confirmation ("Copied"), raised by `infoRaised`. */
	readonly tone: "danger" | "success";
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
				return { payload: { id: nanoid(), failure, tone: "danger" as const } };
			},
		},
		/** A short confirmation of something that worked: the same toast stack, in the success tone. */
		infoRaised: {
			reducer(state, action: PayloadAction<Notice>) {
				state.items = [...state.items, action.payload].slice(-maxNotices);
			},
			prepare(message: string) {
				return {
					payload: {
						id: nanoid(),
						failure: { code: "info", title: message },
						tone: "success" as const,
					},
				};
			},
		},
		noticeDismissed(state, action: PayloadAction<string>) {
			state.items = state.items.filter((notice) => notice.id !== action.payload);
		},
	},
});

export const { noticeRaised, infoRaised, noticeDismissed } = noticesSlice.actions;
export const noticesReducer = noticesSlice.reducer;

export interface NoticesRootState {
	readonly notices: NoticesState;
}

export const selectNotices = (state: NoticesRootState) => state.notices.items;
