import { createEntityAdapter, createSelector, createSlice } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { compareTimestamps } from "@/shared/lib/timestamps";
import type {
	MessageCardUpdatedPayload,
	MessageDeletedPayload,
	MessageEditedPayload,
	MessagePostedPayload,
	ThreadSummary,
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
	tombstone,
} from "./channel-events";
import {
	channelThreadsLoaded,
	olderThreadsLoaded,
	spaceThreadsLoaded,
	threadLoaded,
} from "./snapshots";

const threads = createEntityAdapter<ThreadSummary>({
	// Latest activity first, like `list_threads`.
	sortComparer: (a, b) =>
		compareTimestamps(b.lastActivityAt, a.lastActivityAt) || b.id.localeCompare(a.id),
});

interface ThreadsState extends ReturnType<typeof threads.getInitialState> {
	/**
	 * Per space: the cursor for its next older page of threads, or null when there are none. The first page sets it
	 * only once, so reopening a space never forgets older pages already loaded (the cursor marks a position in the
	 * list, which new activity doesn't move).
	 */
	readonly olderCursor: Record<string, string | null>;
}

const initialState: ThreadsState = threads.getInitialState({ olderCursor: {} });

/** Takes a snapshot unless events already brought the thread further (the snapshot is then older). */
function mergeSnapshot(state: ThreadsState, snapshot: ThreadSummary) {
	const known = state.entities[snapshot.id];
	if (!known || compareTimestamps(snapshot.lastActivityAt, known.lastActivityAt) >= 0) {
		threads.setOne(state, { ...snapshot, root: keepNewer(known?.root, snapshot.root) });
	}
}

// Thread summaries per space (channel or direct conversation): seeded by `list_threads`,
// `list_direct_conversation_threads` and `get_thread`, kept live by `message.posted`, `message.edited` and
// `message.deleted`.
const threadsSlice = createSlice({
	name: "threads",
	initialState,
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(channelThreadsLoaded, (state, action) => {
				for (const thread of action.payload.threads) {
					mergeSnapshot(state, thread);
				}
				const spaceId = action.payload.channel.id;
				if (!(spaceId in state.olderCursor)) {
					state.olderCursor[spaceId] = action.payload.nextCursor;
				}
			})
			.addCase(spaceThreadsLoaded, (state, action) => {
				for (const thread of action.payload.threads) {
					mergeSnapshot(state, thread);
				}
				if (!(action.payload.spaceId in state.olderCursor)) {
					state.olderCursor[action.payload.spaceId] = action.payload.nextCursor;
				}
			})
			.addCase(olderThreadsLoaded, (state, action) => {
				for (const thread of action.payload.threads) {
					mergeSnapshot(state, thread);
				}
				state.olderCursor[action.payload.spaceId] = action.payload.nextCursor;
			})
			.addCase(threadLoaded, (state, action) => {
				mergeSnapshot(state, action.payload.thread);
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (isEventOfType<MessageEditedPayload>(event, MESSAGE_EDITED)) {
						// An edited root changes in place; the thread keeps its place and activity.
						const thread = state.entities[event.payload.message_id];
						if (thread) {
							threads.updateOne(state, {
								id: thread.id,
								changes: { root: edited(thread.root, event) },
							});
						}
						continue;
					}
					if (isEventOfType<MessageCardUpdatedPayload>(event, MESSAGE_CARD_UPDATED)) {
						// The hub updated a card on a root (#90): in place, like an edit.
						const thread = state.entities[event.payload.message_id];
						if (thread) {
							threads.updateOne(state, {
								id: thread.id,
								changes: { root: cardUpdated(thread.root, event) },
							});
						}
						continue;
					}
					if (isEventOfType<MessageDeletedPayload>(event, MESSAGE_DELETED)) {
						// A deleted root keeps its thread, as a tombstone; deleting a reply changes no summary.
						const thread = state.entities[event.payload.message_id];
						if (thread) {
							threads.updateOne(state, {
								id: thread.id,
								changes: { root: tombstone(thread.root, event) },
							});
						}
						continue;
					}
					if (!isEventOfType<MessagePostedPayload>(event, MESSAGE_POSTED)) {
						continue;
					}
					const { message_id, thread_id, repo } = event.payload;
					if (message_id === thread_id) {
						if (!state.entities[thread_id]) {
							const root = messageFromEvent(event);
							threads.addOne(state, {
								id: thread_id,
								channelId: root.channelId,
								root,
								replyCount: 0,
								lastActivityAt: root.createdAt,
								...(repo ? { repo } : {}),
							});
						}
						continue;
					}
					// A reply counts once: a snapshot's last activity already includes replies up to then.
					const thread = state.entities[thread_id];
					if (thread && compareTimestamps(event.occurred_at, thread.lastActivityAt) > 0) {
						threads.updateOne(state, {
							id: thread_id,
							changes: { replyCount: thread.replyCount + 1, lastActivityAt: event.occurred_at },
						});
					}
				}
			})
			.addCase(signedOut, () => initialState);
	},
});

export const threadsReducer = threadsSlice.reducer;

export interface ThreadsRootState {
	readonly threads: ThreadsState;
}

const selectors = threads.getSelectors((state: ThreadsRootState) => state.threads);

export const selectThread = (state: ThreadsRootState, threadId: string) =>
	selectors.selectById(state, threadId) ?? null;

/** The cursor for a space's next older page of threads: null when there are none, undefined before its first page. */
export const selectOlderThreadsCursor = (
	state: ThreadsRootState,
	spaceId: string | null,
): string | null | undefined => (spaceId === null ? undefined : state.threads.olderCursor[spaceId]);

/** A space's (channel's or direct conversation's) threads, latest activity first. */
export const selectThreadsInChannel = createSelector(
	[selectors.selectAll, (_state: ThreadsRootState, channelId: string | null) => channelId],
	(all, channelId) => all.filter((thread) => thread.channelId === channelId),
);

/** Every thread in the store, latest activity first. */
export const selectThreads = selectors.selectAll;
