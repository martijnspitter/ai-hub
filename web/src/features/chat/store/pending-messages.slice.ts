import { createAction, createEntityAdapter, createSlice } from "@reduxjs/toolkit";
import type { CommandFailure } from "@/core/commands/command";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { MESSAGE_POSTED, type MessagePostedPayload } from "@/features/channels";
import type { PendingMessage } from "../types/chat.types";

/** Optimistic: a post command is on its way to the hub. */
export const messageSending =
	createAction<Omit<PendingMessage, "status" | "failure" | "messageId">>("chat/messageSending");

/** The hub answered a post: it accepted the message (its id) or refused it (the problem). */
export const pendingMessageSettled = createAction<{
	readonly clientId: string;
	readonly result:
		| { readonly ok: true; readonly messageId: string }
		| { readonly ok: false; readonly failure: CommandFailure };
}>("chat/pendingMessageSettled");

/** The user gave up on a message the hub refused. */
export const pendingMessageDiscarded = createAction<string>("chat/pendingMessageDiscarded");

const pending = createEntityAdapter<PendingMessage, string>({
	selectId: (message) => message.clientId,
});

// Messages on their way: shown at once, until their `message.posted` event arrives (ADR-0018). A refused one stays,
// with its problem, until it is retried or discarded.
const pendingMessagesSlice = createSlice({
	name: "pendingMessages",
	initialState: pending.getInitialState(),
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(messageSending, (state, action) => {
				pending.setOne(state, {
					...action.payload,
					status: "sending",
					failure: null,
					messageId: null,
				});
			})
			.addCase(pendingMessageSettled, (state, action) => {
				const { clientId, result } = action.payload;
				if (!state.entities[clientId]) {
					return;
				}
				pending.updateOne(state, {
					id: clientId,
					changes: result.ok
						? { messageId: result.messageId }
						: { status: "failed", failure: result.failure },
				});
			})
			.addCase(pendingMessageDiscarded, (state, action) => {
				pending.removeOne(state, action.payload);
			})
			.addCase(eventsReceived, (state, action) => {
				const posted = new Set(
					action.payload
						.filter((event) => isEventOfType<MessagePostedPayload>(event, MESSAGE_POSTED))
						.map((event) => (event.payload as MessagePostedPayload).message_id),
				);
				const confirmed = Object.values(state.entities).filter(
					(message) => message?.messageId && posted.has(message.messageId),
				);
				pending.removeMany(
					state,
					confirmed.map((message) => message?.clientId ?? ""),
				);
			})
			.addCase(signedOut, (state) => {
				pending.removeAll(state);
			});
	},
});

export const pendingMessagesReducer = pendingMessagesSlice.reducer;

export interface PendingMessagesRootState {
	readonly pendingMessages: ReturnType<typeof pendingMessagesReducer>;
}

const selectors = pending.getSelectors(
	(state: PendingMessagesRootState) => state.pendingMessages,
);

export const selectPendingMessages = selectors.selectAll;
export const selectPendingMessage = (state: PendingMessagesRootState, clientId: string) =>
	selectors.selectById(state, clientId) ?? null;
