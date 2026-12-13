import { createSlice, nanoid, type PayloadAction } from "@reduxjs/toolkit";
import type { CommandFailure } from "../commands/command";
import { translate } from "../i18n/translate";
import { eventsReceived, isEventOfType } from "./events";

/** A user-visible notice about a failed command, raised by the problem middleware. */
export interface Notice {
	readonly id: string;
	readonly failure: CommandFailure;
	/** `danger` for a failed command; `success` for a short confirmation ("Copied"), raised by `infoRaised`. */
	readonly tone: "danger" | "success";
	/** The one thing to do about it: an action (`actionId`, run with `data`) under a translated label. */
	readonly action?: {
		readonly label: string;
		readonly actionId: string;
		readonly data: Readonly<Record<string, string>>;
	};
}

interface NoticesState {
	readonly items: readonly Notice[];
}

/** The most toasts on screen at once: the oldest give way, so a burst of failures never fills the page. */
const maxNotices = 3;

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
	extraReducers: (builder) => {
		// The runner's daemon answers a "Watch live" request (#706) with the sentence to show: a confirmation, or why it
		// failed, with "Copy terminal command" to fall back to.
		builder.addCase(eventsReceived, (state, action) => {
			for (const event of action.payload) {
				if (!isEventOfType(event, "runner.view_answered")) {
					continue;
				}
				const { result, notice: said, session_id } = event.payload;
				const failed = result === "failed";
				const title = said || translate(failed ? "session.watch.failed" : "session.watch.opened");
				const notice: Notice = {
					id: nanoid(),
					failure: { code: failed ? "view_failed" : "info", title },
					tone: failed ? "danger" : "success",
					...(failed
						? {
								action: {
									label: translate("session.tail.copy"),
									actionId: "session.copyTailCommand",
									data: { sessionId: session_id },
								},
							}
						: {}),
				};
				state.items = [...state.items, notice].slice(-maxNotices);
			}
		});
	},
});

export const { noticeRaised, infoRaised, noticeDismissed } = noticesSlice.actions;
export const noticesReducer = noticesSlice.reducer;

export interface NoticesRootState {
	readonly notices: NoticesState;
}

export const selectNotices = (state: NoticesRootState) => state.notices.items;
