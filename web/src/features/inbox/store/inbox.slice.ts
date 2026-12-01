import { createAction, createEntityAdapter, createSelector, createSlice } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import { compareTimestamps } from "@/shared/lib/timestamps";
import type {
	InboxItem,
	InboxItemChangedPayload,
	InboxItemCreatedPayload,
} from "../types/inbox.types";
import {
	INBOX_ITEM_ACKED,
	INBOX_ITEM_CREATED,
	INBOX_ITEM_DELIVERED,
	INBOX_ITEM_DISMISSED,
	INBOX_ITEM_DONE,
} from "./inbox-events";

/** `list_inbox` answered: every open item. */
export const inboxLoaded = createAction<readonly InboxItem[]>("inbox/inboxLoaded");

/** Optimistic: an item is being marked done, so it leaves the list at once. */
export const inboxItemCompleting = createAction<string>("inbox/inboxItemCompleting");

const items = createEntityAdapter<InboxItem>({
	// Newest first, like `list_inbox`.
	sortComparer: (a, b) => compareTimestamps(b.createdAt, a.createdAt) || b.id.localeCompare(a.id),
});

interface InboxState {
	readonly items: ReturnType<typeof items.getInitialState>;
	/** Whose inbox this is: who the web acts as. Inbox events of anyone else (e.g. your agent) are skipped. */
	readonly recipientId: string | null;
	/** `inbox_pending` from bootstrap: the count to show until `list_inbox` answers. */
	readonly bootstrapPending: number;
	readonly loaded: boolean;
}

const initialState: InboxState = {
	items: items.getInitialState(),
	recipientId: null,
	bootstrapPending: 0,
	loaded: false,
};

// Client-side projection of your inbox: open items only (pending, delivered, acked). Seeded by `list_inbox`, kept live
// by `inbox.*` events; done and dismissed items leave it.
const inboxSlice = createSlice({
	name: "inbox",
	initialState,
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(bootstrapReceived, (state, action) => {
				state.recipientId = action.payload.me.acting_as.id;
				state.bootstrapPending = action.payload.inbox_pending;
			})
			.addCase(inboxLoaded, (state, action) => {
				items.setAll(state.items, action.payload);
				state.loaded = true;
			})
			.addCase(inboxItemCompleting, (state, action) => {
				items.removeOne(state.items, action.payload);
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					const payload = event.payload as Partial<InboxItemChangedPayload>;
					if (!event.type.startsWith("inbox.") || payload.recipient_id !== state.recipientId) {
						continue;
					}
					if (isEventOfType<InboxItemCreatedPayload>(event, INBOX_ITEM_CREATED)) {
						const { item_id, kind, message_id, thread_id, space_id } = event.payload;
						items.addOne(state.items, {
							id: item_id,
							kind,
							state: "pending",
							messageId: message_id,
							threadId: thread_id,
							spaceId: space_id,
							createdAt: event.occurred_at,
							message: null,
						});
						if (!state.loaded) {
							state.bootstrapPending += 1;
						}
					} else if (event.type === INBOX_ITEM_DELIVERED || event.type === INBOX_ITEM_ACKED) {
						items.updateOne(state.items, {
							id: payload.item_id ?? "",
							changes: { state: event.type === INBOX_ITEM_ACKED ? "acked" : "delivered" },
						});
					} else if (event.type === INBOX_ITEM_DONE || event.type === INBOX_ITEM_DISMISSED) {
						if (
							!state.loaded &&
							state.bootstrapPending > 0 &&
							!state.items.entities[payload.item_id ?? ""]
						) {
							state.bootstrapPending -= 1;
						}
						items.removeOne(state.items, payload.item_id ?? "");
					}
				}
			})
			.addCase(signedOut, () => initialState);
	},
});

export const inboxReducer = inboxSlice.reducer;

export interface InboxRootState {
	readonly inbox: ReturnType<typeof inboxReducer>;
}

const selectors = items.getSelectors((state: InboxRootState) => state.inbox.items);

/** Your open inbox items, newest first. */
export const selectInboxItems = selectors.selectAll;

export const selectInboxLoaded = (state: InboxRootState) => state.inbox.loaded;

/** How many items need you: from the list once loaded, from bootstrap until then. */
export const selectInboxCount = (state: InboxRootState) =>
	state.inbox.loaded ? state.inbox.items.ids.length : state.inbox.bootstrapPending;

/** Open item ids per space, for unread markers. */
export const selectInboxItemIdsBySpace = createSelector([selectInboxItems], (all) => {
	const out: Record<string, string[]> = {};
	for (const item of all) {
		const ids = out[item.spaceId] ?? [];
		ids.push(item.id);
		out[item.spaceId] = ids;
	}
	return out as Readonly<Record<string, readonly string[]>>;
});
