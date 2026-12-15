import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";
import type { ScheduledMessage } from "../types/scheduled-message.types";

interface ScheduledMessagesState {
	readonly byId: Readonly<Record<string, ScheduledMessage>>;
	/** The list was read once: until then the page says loading, not empty. */
	readonly loaded: boolean;
}

const initialState: ScheduledMessagesState = { byId: {}, loaded: false };

// Your own pending messages. A read replaces them (it is the whole list); a saved message merges by id. Until the hub's
// events are wired (#309), the commands dispatch what the hub answered; then `message.scheduled`, `message.schedule_edited`
// and `message.schedule_cancelled` become extra reducers here and the commands stop dispatching.
const scheduledMessagesSlice = createSlice({
	name: "scheduledMessages",
	initialState,
	reducers: {
		scheduledMessagesLoaded(_state, action: PayloadAction<readonly ScheduledMessage[]>) {
			return {
				byId: Object.fromEntries(action.payload.map((message) => [message.id, message])),
				loaded: true,
			};
		},
		scheduledMessageSaved(state, action: PayloadAction<ScheduledMessage>) {
			state.byId[action.payload.id] = action.payload;
		},
		scheduledMessageRemoved(state, action: PayloadAction<string>) {
			delete state.byId[action.payload];
		},
	},
	extraReducers: (builder) => {
		builder.addCase(signedOut, () => initialState);
	},
});

export const { scheduledMessagesLoaded, scheduledMessageSaved, scheduledMessageRemoved } =
	scheduledMessagesSlice.actions;
export const scheduledMessagesReducer = scheduledMessagesSlice.reducer;

export interface ScheduledMessagesRootState {
	readonly scheduledMessages: ScheduledMessagesState;
}

export const selectScheduledById = (state: ScheduledMessagesRootState) =>
	state.scheduledMessages.byId;
export const selectScheduledLoaded = (state: ScheduledMessagesRootState) =>
	state.scheduledMessages.loaded;
