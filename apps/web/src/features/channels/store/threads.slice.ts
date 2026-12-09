import { createEntityAdapter, createSelector, createSlice } from "@reduxjs/toolkit";
import { eventsReceived, type HubEvent, isEventOfType } from "@/core/store/events";
import { nameChangeOf } from "@/core/store/name-changes";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import { compareTimestamps } from "@/shared/lib/timestamps";
import type { ThreadSummary } from "../types/channel.types";
import { toNotifyMode } from "../types/channel.types";
import {
	cardUpdated,
	edited,
	keepNewer,
	MESSAGE_CARD_UPDATED,
	MESSAGE_DELETED,
	MESSAGE_EDITED,
	MESSAGE_POSTED,
	messageFromEvent,
	REPO_ADDED,
	REPO_REMOVED,
	renamedMessage,
	THREAD_ARCHIVED,
	THREAD_CLOSED,
	THREAD_NOTIFY_SET,
	THREAD_REOPENED,
	THREAD_UNARCHIVED,
	tombstone,
} from "./channel-events";
import {
	archivedThreadsLoaded,
	channelThreadsLoaded,
	olderThreadsLoaded,
	sidebarThreadsLoaded,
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
	/** Who the web acts as: only their own `thread.notify_set` changes a thread's setting. */
	readonly meId: string;
}

const initialState: ThreadsState = threads.getInitialState({ olderCursor: {}, meId: "" });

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
			.addCase(bootstrapReceived, (state, action) => {
				state.meId = action.payload.me.acting_as.id;
			})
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
			.addCase(sidebarThreadsLoaded, (state, action) => {
				for (const thread of action.payload.threads) {
					mergeSnapshot(state, thread);
				}
			})
			.addCase(archivedThreadsLoaded, (state, action) => {
				for (const thread of action.payload.threads) {
					mergeSnapshot(state, thread);
				}
			})
			.addCase(threadLoaded, (state, action) => {
				mergeSnapshot(state, action.payload.thread);
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					const rename = nameChangeOf(event);
					if (rename) {
						for (const thread of Object.values(state.entities)) {
							const root = renamedMessage(thread.root, rename);
							if (root !== thread.root) {
								threads.updateOne(state, { id: thread.id, changes: { root } });
							}
						}
						continue;
					}
					const change = stateChange(event);
					if (change) {
						const thread = state.entities[change.id];
						if (thread) {
							const {
								closeReason: _reason,
								closedAt: _closed,
								archivedAt: _archived,
								...rest
							} = thread;
							threads.setOne(state, { ...rest, ...change.changes });
						}
						continue;
					}
					if (isEventOfType(event, REPO_REMOVED) || isEventOfType(event, REPO_ADDED)) {
						// A repo an admin took off the org's list (or put back) changes how the threads that keep it read it (#617).
						const removed = event.type === REPO_REMOVED;
						for (const thread of Object.values(state.entities)) {
							if (thread.repo === event.payload.remote && !!thread.repoRemoved !== removed) {
								const { repoRemoved: _old, ...rest } = thread;
								threads.setOne(state, removed ? { ...rest, repoRemoved: true } : rest);
							}
						}
						continue;
					}
					if (isEventOfType(event, THREAD_NOTIFY_SET)) {
						// Your own setting only (your agent's is separate, ADR-0027).
						const { thread_id, actor_id, mode } = event.payload;
						if (actor_id === state.meId && state.entities[thread_id]) {
							threads.updateOne(state, {
								id: thread_id,
								changes: { notify: toNotifyMode(mode) },
							});
						}
						continue;
					}
					if (isEventOfType(event, MESSAGE_EDITED)) {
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
					if (isEventOfType(event, MESSAGE_CARD_UPDATED)) {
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
					if (isEventOfType(event, MESSAGE_DELETED)) {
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
					if (!isEventOfType(event, MESSAGE_POSTED)) {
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
								state: "open",
								nothingOpen: false,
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
							// A reply means something is going on: the hub's "nothing open" suggestion no longer holds.
							changes: {
								replyCount: thread.replyCount + 1,
								lastActivityAt: event.occurred_at,
								nothingOpen: false,
							},
						});
					}
				}
			})
			.addCase(signedOut, () => initialState);
	},
});

/**
 * What a `thread.closed`, `thread.reopened`, `thread.archived` or `thread.unarchived` event makes of a thread's state
 * (#287), as the fields that replace the old ones (the close reason and times are dropped first); null for any other
 * event. A reopened archived thread arrives as `thread.unarchived` (closed again) and then `thread.reopened`.
 */
function stateChange(
	event: HubEvent,
): { readonly id: string; readonly changes: Partial<ThreadSummary> } | null {
	if (isEventOfType(event, THREAD_CLOSED)) {
		const { thread_id, reason } = event.payload;
		return {
			id: thread_id,
			changes: {
				state: "closed",
				closeReason: reason === "inactive" ? "inactive" : "manual",
				closedAt: event.occurred_at,
				nothingOpen: false,
			},
		};
	}
	if (isEventOfType(event, THREAD_ARCHIVED)) {
		return {
			id: event.payload.thread_id,
			changes: { state: "archived", archivedAt: event.occurred_at, nothingOpen: false },
		};
	}
	if (isEventOfType(event, THREAD_UNARCHIVED)) {
		return { id: event.payload.thread_id, changes: { state: "closed", nothingOpen: false } };
	}
	if (isEventOfType(event, THREAD_REOPENED)) {
		return { id: event.payload.thread_id, changes: { state: "open" } };
	}
	return null;
}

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

/** A space's threads that are not archived (#287): what lists, the sidebar and the command centre show. */
export const selectLiveThreadsInChannel = createSelector([selectThreadsInChannel], (all) =>
	all.filter((thread) => thread.state !== "archived"),
);

/** A space's archived threads, latest activity first: the channel's "Archived" filter. */
export const selectArchivedThreadsInChannel = createSelector([selectThreadsInChannel], (all) =>
	all.filter((thread) => thread.state === "archived"),
);
