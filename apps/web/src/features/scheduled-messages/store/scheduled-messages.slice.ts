import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { MESSAGE_POSTED } from "@/features/channels";
import type { ScheduledMessage } from "../types/scheduled-message.types";
import {
	MESSAGE_SCHEDULE_CANCELLED,
	MESSAGE_SCHEDULE_EDITED,
	MESSAGE_SCHEDULE_FAILED,
	MESSAGE_SCHEDULED,
} from "./scheduled-events";

interface ScheduledMessagesState {
	readonly byId: Readonly<Record<string, ScheduledMessage>>;
	/** Cancelled or sent: a read that was taken before that must not bring them back. */
	readonly closed: Readonly<Record<string, true>>;
	/** The list was read once: until then the page says loading, not empty. */
	readonly loaded: boolean;
}

const initialState: ScheduledMessagesState = { byId: {}, closed: {}, loaded: false };

/** Whether `candidate` is newer than what is known: one more edit, or (same edit) it failed meanwhile. */
function isNewer(candidate: ScheduledMessage, known: ScheduledMessage | undefined): boolean {
	return (
		known === undefined ||
		candidate.version > known.version ||
		(candidate.version === known.version &&
			candidate.state === "failed" &&
			known.state !== "failed")
	);
}

// Your own scheduled messages (#309), kept live by the events on your own stream: `message.scheduled` adds one,
// `message.schedule_edited` changes it, `message.schedule_failed` marks it failed, `message.schedule_cancelled` and the
// `message.posted` that carries its `scheduled_id` take it away. `list_scheduled_messages` seeds it: a snapshot can be
// older than an event that overtook it, so it merges by id (the newest version wins) and never brings back a closed one.
// An edit or a failure for one not known is ignored: the read that follows has it.
const scheduledMessagesSlice = createSlice({
	name: "scheduledMessages",
	initialState,
	reducers: {
		scheduledMessagesLoaded(state, action: PayloadAction<readonly ScheduledMessage[]>) {
			for (const message of action.payload) {
				if (!state.closed[message.id] && isNewer(message, state.byId[message.id])) {
					state.byId[message.id] = message;
				}
			}
			state.loaded = true;
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(signedOut, () => initialState)
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (isEventOfType(event, MESSAGE_SCHEDULED)) {
						const { scheduled_id, message_id, thread_id, space_id, body, send_at } = event.payload;
						if (!state.closed[scheduled_id] && !state.byId[scheduled_id]) {
							state.byId[scheduled_id] = {
								id: scheduled_id,
								spaceId: space_id,
								// A new thread's id is the id of its first message.
								threadId: thread_id === message_id ? null : thread_id,
								body,
								sendAt: send_at,
								version: 1,
								state: "pending",
								failure: null,
							};
						}
					} else if (isEventOfType(event, MESSAGE_SCHEDULE_EDITED)) {
						const { scheduled_id, body, send_at, version } = event.payload;
						const known = state.byId[scheduled_id];
						if (known && version > known.version) {
							state.byId[scheduled_id] = { ...known, body, sendAt: send_at, version };
						}
					} else if (isEventOfType(event, MESSAGE_SCHEDULE_FAILED)) {
						const { scheduled_id, code, message } = event.payload;
						const known = state.byId[scheduled_id];
						if (known) {
							state.byId[scheduled_id] = { ...known, state: "failed", failure: { code, message } };
						}
					} else if (isEventOfType(event, MESSAGE_SCHEDULE_CANCELLED)) {
						delete state.byId[event.payload.scheduled_id];
						state.closed[event.payload.scheduled_id] = true;
					} else if (isEventOfType(event, MESSAGE_POSTED) && event.payload.scheduled_id) {
						delete state.byId[event.payload.scheduled_id];
						state.closed[event.payload.scheduled_id] = true;
					}
				}
			});
	},
});

export const { scheduledMessagesLoaded } = scheduledMessagesSlice.actions;
export const scheduledMessagesReducer = scheduledMessagesSlice.reducer;

export interface ScheduledMessagesRootState {
	readonly scheduledMessages: ScheduledMessagesState;
}

export const selectScheduledById = (state: ScheduledMessagesRootState) =>
	state.scheduledMessages.byId;
export const selectScheduledLoaded = (state: ScheduledMessagesRootState) =>
	state.scheduledMessages.loaded;
