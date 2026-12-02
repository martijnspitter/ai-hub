import { createAction, createSlice } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import {
	INBOX_ITEM_CREATED,
	INBOX_ITEM_DISMISSED,
	INBOX_ITEM_DONE,
	type InboxItemChangedPayload,
	type InboxItemCreatedPayload,
} from "@/features/inbox";
import type { InboxArrival, NotificationSettings } from "../types/notifications.types";

/** The opt-in or the browser's permission was read or changed. */
export const notificationSettingsChanged = createAction<NotificationSettings>(
	"notifications/notificationSettingsChanged",
);

/** An arrival was shown (or skipped because the app was in view): it leaves the queue. */
export const inboxArrivalHandled = createAction<string>("notifications/inboxArrivalHandled");

interface NotificationsState extends NotificationSettings {
	/** Whose inbox notifies: who the web acts as. */
	readonly recipientId: string | null;
	/** Inbox items that arrived while notifications were on, oldest first. */
	readonly arrivals: readonly InboxArrival[];
}

const initialState: NotificationsState = {
	enabled: false,
	permission: "default",
	recipientId: null,
	arrivals: [],
};

// Queues your new inbox items (`inbox.item_created` events, so never the backlog a snapshot brings) while
// notifications are on. Items that are done or dismissed before they are shown leave the queue.
const notificationsSlice = createSlice({
	name: "notifications",
	initialState,
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(bootstrapReceived, (state, action) => {
				state.recipientId = action.payload.me.acting_as.id;
			})
			.addCase(notificationSettingsChanged, (state, action) => {
				state.enabled = action.payload.enabled;
				state.permission = action.payload.permission;
				if (!state.enabled) {
					state.arrivals = [];
				}
			})
			.addCase(inboxArrivalHandled, (state, action) => {
				state.arrivals = state.arrivals.filter((arrival) => arrival.itemId !== action.payload);
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					const payload = event.payload as Partial<InboxItemChangedPayload>;
					if (!event.type.startsWith("inbox.") || payload.recipient_id !== state.recipientId) {
						continue;
					}
					if (isEventOfType<InboxItemCreatedPayload>(event, INBOX_ITEM_CREATED) && state.enabled) {
						const { item_id, kind, message_id, thread_id, space_id } = event.payload;
						if (!state.arrivals.some((arrival) => arrival.itemId === item_id)) {
							state.arrivals.push({
								itemId: item_id,
								kind,
								messageId: message_id,
								threadId: thread_id,
								spaceId: space_id,
							});
						}
					} else if (event.type === INBOX_ITEM_DONE || event.type === INBOX_ITEM_DISMISSED) {
						state.arrivals = state.arrivals.filter((arrival) => arrival.itemId !== payload.item_id);
					}
				}
			})
			.addCase(signedOut, () => initialState);
	},
});

export const notificationsReducer = notificationsSlice.reducer;

export interface NotificationsRootState {
	readonly notifications: ReturnType<typeof notificationsReducer>;
}

export const selectNotificationSettings = (
	state: NotificationsRootState,
): NotificationSettings => ({
	enabled: state.notifications.enabled,
	permission: state.notifications.permission,
});

export const selectInboxArrivals = (state: NotificationsRootState) => state.notifications.arrivals;
