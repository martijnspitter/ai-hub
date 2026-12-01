import { createEntityAdapter, createSelector, createSlice } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { compareTimestamps } from "@/shared/lib/timestamps";
import type { Message, MessagePostedPayload } from "../types/channel.types";
import { MESSAGE_POSTED, messageFromEvent } from "./channel-events";
import { threadLoaded } from "./snapshots";

const messages = createEntityAdapter<Message>({
	// Oldest first, like `get_thread`.
	sortComparer: (a, b) => compareTimestamps(a.createdAt, b.createdAt) || a.id.localeCompare(b.id),
});

// Messages by id: seeded by `get_thread`, kept live by `message.posted`. Events are kept even for a thread whose
// snapshot is still loading, so a message posted meanwhile isn't lost when the (older) snapshot lands.
const messagesSlice = createSlice({
	name: "messages",
	initialState: messages.getInitialState(),
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(threadLoaded, (state, action) => {
				messages.upsertMany(state, action.payload.messages);
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (isEventOfType<MessagePostedPayload>(event, MESSAGE_POSTED)) {
						messages.addOne(state, messageFromEvent(event));
					}
				}
			})
			.addCase(signedOut, (state) => {
				messages.removeAll(state);
			});
	},
});

export const messagesReducer = messagesSlice.reducer;
type MessagesState = ReturnType<typeof messagesReducer>;

export interface MessagesRootState {
	readonly messages: MessagesState;
}

const selectors = messages.getSelectors((state: MessagesRootState) => state.messages);

/** A thread's messages, oldest first. */
export const selectThreadMessages = createSelector(
	[selectors.selectAll, (_state: MessagesRootState, threadId: string) => threadId],
	(all, threadId) => all.filter((message) => message.threadId === threadId),
);

/** A message by id, if an event or a snapshot brought it. */
export const selectMessage = (state: MessagesRootState, messageId: string) =>
	selectors.selectById(state, messageId) ?? null;
