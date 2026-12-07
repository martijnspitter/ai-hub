import { createEntityAdapter, createSelector, createSlice } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { nameChangeOf } from "@/core/store/name-changes";
import { signedOut } from "@/core/store/session";
import { compareTimestamps } from "@/shared/lib/timestamps";
import type {
	Message,
	MessageCardUpdatedPayload,
	MessageDeletedPayload,
	MessageEditedPayload,
	MessagePostedPayload,
	ReactionChangedPayload,
} from "../types/channel.types";
import {
	cardUpdated,
	edited,
	keepNewer,
	MESSAGE_CARD_UPDATED,
	MESSAGE_DELETED,
	MESSAGE_EDITED,
	MESSAGE_POSTED,
	messageFromEvent,
	questionDeleted,
	REACTION_ADDED,
	REACTION_REMOVED,
	reacted,
	renamedMessage,
	tombstone,
} from "./channel-events";
import { threadLoaded } from "./snapshots";

const messages = createEntityAdapter<Message>({
	// Oldest first, like `get_thread`.
	sortComparer: (a, b) => compareTimestamps(a.createdAt, b.createdAt) || a.id.localeCompare(b.id),
});

// Messages by id: seeded by `get_thread`, kept live by `message.posted`, `message.edited` and `message.deleted`.
// Events are kept even for a thread whose snapshot is still loading, so a message posted (edited, deleted) meanwhile
// isn't lost when the (older) snapshot lands.
const messagesSlice = createSlice({
	name: "messages",
	initialState: messages.getInitialState(),
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(threadLoaded, (state, action) => {
				messages.setMany(
					state,
					action.payload.messages.map((m) => keepNewer(state.entities[m.id], m)),
				);
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					const rename = nameChangeOf(event);
					if (rename) {
						for (const message of Object.values(state.entities)) {
							const next = renamedMessage(message, rename);
							if (next !== message) {
								messages.setOne(state, next);
							}
						}
						continue;
					}
					if (isEventOfType<MessagePostedPayload>(event, MESSAGE_POSTED)) {
						messages.addOne(state, messageFromEvent(event));
					} else if (isEventOfType<MessageEditedPayload>(event, MESSAGE_EDITED)) {
						const known = state.entities[event.payload.message_id];
						if (known) {
							messages.setOne(state, edited(known, event));
						}
					} else if (isEventOfType<MessageCardUpdatedPayload>(event, MESSAGE_CARD_UPDATED)) {
						const known = state.entities[event.payload.message_id];
						if (known) {
							messages.setOne(state, cardUpdated(known, event));
						}
					} else if (isEventOfType<MessageDeletedPayload>(event, MESSAGE_DELETED)) {
						const known = state.entities[event.payload.message_id];
						if (known) {
							messages.setOne(state, tombstone(known, event));
						}
						// The answers to a deleted question stay, without the question (#341).
						messages.setMany(
							state,
							questionDeleted(Object.values(state.entities), event.payload.message_id),
						);
					} else if (
						isEventOfType<ReactionChangedPayload>(event, REACTION_ADDED) ||
						isEventOfType<ReactionChangedPayload>(event, REACTION_REMOVED)
					) {
						const known = state.entities[event.payload.message_id];
						if (known) {
							messages.setOne(
								state,
								reacted(known, event.actor, event.payload.emoji, event.type === REACTION_ADDED),
							);
						}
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
