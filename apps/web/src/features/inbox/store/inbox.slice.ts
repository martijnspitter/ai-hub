import { createAction, createEntityAdapter, createSelector, createSlice } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { nameChangeOf } from "@/core/store/name-changes";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import { toAskDetail } from "@/features/asks";
import { renamedMessage } from "@/features/channels";
import { compareTimestamps } from "@/shared/lib/timestamps";
import type {
	AskState,
	InboxAsk,
	InboxItem,
	InboxScheduled,
	ThreadTextAsk,
} from "../types/inbox.types";
import {
	ASK_ANSWERED,
	ASK_CANCELLED,
	ASK_CREATED,
	ASK_EXPIRED,
	INBOX_ITEM_ACKED,
	INBOX_ITEM_CREATED,
	INBOX_ITEM_DELIVERED,
	INBOX_ITEM_DISMISSED,
	INBOX_ITEM_DONE,
	isAskClosedEvent,
	isInboxItemEvent,
	MESSAGE_POSTED,
	MESSAGE_SCHEDULE_CANCELLED,
	MESSAGE_SCHEDULE_EDITED,
	MESSAGE_SCHEDULE_FAILED,
	MESSAGE_SCHEDULED,
} from "./inbox-events";
import { askAnswering } from "./pending-answers.slice";

/** `list_inbox` answered: every open item. */
export const inboxLoaded = createAction<readonly InboxItem[]>("inbox/inboxLoaded");

/** Optimistic: an item is being marked done, so it leaves the list at once. */
export const inboxItemCompleting = createAction<string>("inbox/inboxItemCompleting");

/**
 * Optimistic: a thread is being marked read, so its open mention, dm and reply items leave the list at once. Asks stay:
 * seeing one doesn't answer it.
 */
export const inboxThreadReading = createAction<string>("inbox/inboxThreadReading");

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
	/** Asks you can see, by the message that is their question: what an item of kind ask shows. */
	readonly asks: Readonly<Record<string, InboxAsk>>;
	/**
	 * Your scheduled messages that wait or failed (#309), by scheduled id: what an item of kind scheduled_message_failed shows
	 * when it arrived as an event. One that is posted or cancelled is forgotten.
	 */
	readonly scheduledNotes: Readonly<Record<string, InboxScheduled>>;
}

/** The state each event that closes an ask leaves it in. */
const askClosedStates: Readonly<Record<string, AskState>> = {
	[ASK_ANSWERED]: "answered",
	[ASK_EXPIRED]: "expired",
	[ASK_CANCELLED]: "cancelled",
};

const initialState: InboxState = {
	items: items.getInitialState(),
	recipientId: null,
	bootstrapPending: 0,
	loaded: false,
	asks: {},
	scheduledNotes: {},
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
				for (const item of action.payload) {
					if (item.ask) {
						state.asks[item.ask.messageId] = { ...item.ask, options: [...item.ask.options] };
					}
					if (item.scheduled) {
						state.scheduledNotes[item.scheduled.id] = item.scheduled;
					}
				}
				state.loaded = true;
			})
			.addCase(inboxItemCompleting, (state, action) => {
				items.removeOne(state.items, action.payload);
			})
			.addCase(askAnswering, (state, action) => {
				if (action.payload.itemId !== null) {
					items.removeOne(state.items, action.payload.itemId);
				}
			})
			.addCase(inboxThreadReading, (state, action) => {
				items.removeMany(
					state.items,
					state.items.ids.filter((id) => {
						const item = state.items.entities[id];
						return (
							item?.threadId === action.payload &&
							item.kind !== "ask" &&
							item.kind !== "scheduled_message_failed"
						);
					}),
				);
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					const rename = nameChangeOf(event);
					if (rename) {
						// The message an item embeds carries its author's name (#402).
						for (const item of Object.values(state.items.entities)) {
							const message = item.message && renamedMessage(item.message, rename);
							if (message && message !== item.message) {
								items.updateOne(state.items, { id: item.id, changes: { message } });
							}
						}
						continue;
					}
					if (isEventOfType(event, ASK_CREATED)) {
						const { ask_id, kind, options, message_id, irreversible } = event.payload;
						state.asks[message_id] = {
							id: ask_id,
							kind,
							state: "open",
							options: [...(options ?? [])],
							messageId: message_id,
							irreversible: irreversible === true,
							detail: toAskDetail(event.payload),
						};
						continue;
					}
					if (isAskClosedEvent(event)) {
						const { message_id } = event.payload;
						const ask = state.asks[message_id];
						const closedState = askClosedStates[event.type];
						if (ask && closedState) {
							state.asks[message_id] = { ...ask, state: closedState };
						}
						continue;
					}
					if (isEventOfType(event, MESSAGE_SCHEDULED)) {
						const { scheduled_id, message_id, thread_id, body } = event.payload;
						state.scheduledNotes[scheduled_id] = {
							id: scheduled_id,
							kind: message_id === thread_id ? "new_thread" : "reply",
							body,
							failureCode: "",
							failureMessage: "",
						};
						continue;
					}
					if (isEventOfType(event, MESSAGE_SCHEDULE_EDITED)) {
						const note = state.scheduledNotes[event.payload.scheduled_id];
						if (note) {
							state.scheduledNotes[note.id] = { ...note, body: event.payload.body };
						}
						continue;
					}
					if (isEventOfType(event, MESSAGE_SCHEDULE_FAILED)) {
						const { scheduled_id, message_id, thread_id, code, message } = event.payload;
						const note = state.scheduledNotes[scheduled_id] ?? {
							id: scheduled_id,
							kind: message_id === thread_id ? "new_thread" : "reply",
							body: "",
						};
						state.scheduledNotes[scheduled_id] = {
							...note,
							failureCode: code,
							failureMessage: message,
						};
						continue;
					}
					if (isEventOfType(event, MESSAGE_SCHEDULE_CANCELLED)) {
						delete state.scheduledNotes[event.payload.scheduled_id];
						continue;
					}
					if (isEventOfType(event, MESSAGE_POSTED)) {
						if (event.payload.scheduled_id) {
							delete state.scheduledNotes[event.payload.scheduled_id];
						}
						continue;
					}
					if (!isInboxItemEvent(event) || event.payload.recipient_id !== state.recipientId) {
						continue;
					}
					const payload = event.payload;
					if (isEventOfType(event, INBOX_ITEM_CREATED)) {
						const { item_id, kind, message_id, thread_id, space_id, scheduled_id } = event.payload;
						items.addOne(state.items, {
							id: item_id,
							kind,
							state: "pending",
							messageId: message_id,
							threadId: thread_id,
							spaceId: space_id,
							createdAt: event.occurred_at,
							message: null,
							ask: null,
							scheduledId: scheduled_id ?? "",
							scheduled: null,
						});
						if (!state.loaded) {
							state.bootstrapPending += 1;
						}
					} else if (event.type === INBOX_ITEM_DELIVERED || event.type === INBOX_ITEM_ACKED) {
						items.updateOne(state.items, {
							id: payload.item_id,
							changes: { state: event.type === INBOX_ITEM_ACKED ? "acked" : "delivered" },
						});
					} else if (event.type === INBOX_ITEM_DONE || event.type === INBOX_ITEM_DISMISSED) {
						if (
							!state.loaded &&
							state.bootstrapPending > 0 &&
							!state.items.entities[payload.item_id]
						) {
							state.bootstrapPending -= 1;
						}
						items.removeOne(state.items, payload.item_id);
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

/** What the hub said about this scheduled message: its text and why it was not posted, if known. */
export const selectScheduledNote = (
	state: InboxRootState,
	scheduledId: string,
): InboxScheduled | null => state.inbox.scheduledNotes[scheduledId] ?? null;

/** The ask whose question is this message, if you can see it. */
export const selectInboxAsk = (state: InboxRootState, messageId: string): InboxAsk | null =>
	state.inbox.asks[messageId] ?? null;

/**
 * Open item ids per space, for unread markers; opening the space marks them done. Asks aren't among them: seeing an
 * ask doesn't answer it, so its item stays until it is answered.
 */
export const selectInboxItemIdsBySpace = createSelector([selectInboxItems], (all) => {
	const out: Record<string, string[]> = {};
	for (const item of all) {
		// An ask stays until answered; a scheduled message that wasn't posted is about no message in this space (#309).
		if (item.kind === "ask" || item.kind === "scheduled_message_failed") {
			continue;
		}
		const ids = out[item.spaceId] ?? [];
		ids.push(item.id);
		out[item.spaceId] = ids;
	}
	return out as Readonly<Record<string, readonly string[]>>;
});

/**
 * The spaces where something needs you: an open mention or ask. A muted channel shows a dot for these instead of a
 * count (#295): the hub never mutes them.
 */
export const selectSpacesNeedingYou = createSelector([selectInboxItems], (all) => {
	const out: Record<string, true> = {};
	for (const item of all) {
		if (item.kind === "mention" || item.kind === "ask") {
			out[item.spaceId] = true;
		}
	}
	return out as Readonly<Record<string, true>>;
});

/** How many open items each thread has (asks aside, as above), for the unread markers of a space's thread list. */
export const selectInboxItemCountByThread = createSelector([selectInboxItems], (all) => {
	const out: Record<string, number> = {};
	for (const item of all) {
		if (item.kind !== "ask" && item.kind !== "scheduled_message_failed") {
			out[item.threadId] = (out[item.threadId] ?? 0) + 1;
		}
	}
	return out as Readonly<Record<string, number>>;
});

/**
 * The open text asks for you in each thread, newest first (#271): a reply there answers the newest one. Choice, approve
 * and wake asks aren't among them: a reply never answers those (the hub only clears your item of a choice or approve ask).
 */
export const selectOpenTextAsksByThread = createSelector(
	[selectInboxItems, (state: InboxRootState) => state.inbox.asks],
	(all, asks) => {
		const out: Record<string, ThreadTextAsk[]> = {};
		for (const item of all) {
			const ask = item.kind === "ask" ? asks[item.messageId] : undefined;
			if (ask?.kind === "text" && ask.state === "open") {
				const here = out[item.threadId] ?? [];
				here.push({ askId: ask.id, messageId: ask.messageId });
				out[item.threadId] = here;
			}
		}
		return out as Readonly<Record<string, readonly ThreadTextAsk[]>>;
	},
);
