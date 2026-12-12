import { createSelector, createSlice } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import type { UiPrefsRootState } from "@/core/store/ui-prefs.slice";
import { unfoldedSpaceId } from "@/core/types/ui-prefs.types";
import {
	MESSAGE_POSTED,
	sidebarThreadsLoaded,
	type ThreadSummary,
	type ThreadsRootState,
} from "@/features/channels";
import { type ListedThreads, SHOWN_THREADS, shownThreads } from "../services/shown-threads.mapper";

interface ChannelThreadsState {
	/** Who your unit is (ADR-0005): you and your personal agent. A message of either, or one mentioning either, is yours. */
	readonly unit: readonly string[];
	/** Per channel the sidebar loaded: the threads `list_threads` listed for it, kept in order by events. */
	readonly byChannel: Readonly<Record<string, ListedThreads>>;
}

const initialState: ChannelThreadsState = { unit: [], byChannel: {} };

// Which threads the sidebar lists under a channel (#553). `list_threads?participant=me` seeds it (else the channel's
// most active ones, which the threads slice already keeps live by itself); `message.posted` then moves a thread of
// your unit to the front: a reply you or your agent wrote, or one that mentions you, in any thread of a loaded channel.
const channelThreadsSlice = createSlice({
	name: "channelThreads",
	initialState,
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(bootstrapReceived, (state, action) => {
				state.unit = [action.payload.me.user.id, action.payload.me.agent.id];
			})
			.addCase(sidebarThreadsLoaded, (state, action) => {
				const { channelId, kind, threads } = action.payload;
				state.byChannel[channelId] = { kind, ids: threads.map((thread) => thread.id) };
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (!isEventOfType(event, MESSAGE_POSTED)) {
						continue;
					}
					const { space_id, thread_id, author_id, mentions } = event.payload;
					const listed = state.byChannel[space_id];
					const yours =
						state.unit.includes(author_id) ||
						(mentions ?? []).some((id) => state.unit.includes(id));
					if (!listed || !yours) {
						continue;
					}
					// Once you are in a thread of the channel, the "most active" fallback no longer applies.
					const rest = listed.kind === "mine" ? listed.ids.filter((id) => id !== thread_id) : [];
					state.byChannel[space_id] = { kind: "mine", ids: [thread_id, ...rest] };
				}
			})
			.addCase(signedOut, () => initialState);
	},
});

export const channelThreadsReducer = channelThreadsSlice.reducer;

export interface ChannelThreadsRootState extends ThreadsRootState, UiPrefsRootState {
	readonly channelThreads: ChannelThreadsState;
}

const allThreads = createSelector([(state: ChannelThreadsRootState) => state.threads], (threads) =>
	threads.ids
		.map((id) => threads.entities[id])
		.filter((thread): thread is ThreadSummary => thread !== undefined),
);

/** The threads shown under each unfolded channel, by channel id; the rows of the sidebar's channels, newest first. */
export const selectShownThreads = createSelector(
	[
		allThreads,
		(state: ChannelThreadsRootState) => state.threads.entities,
		(state: ChannelThreadsRootState) => state.channelThreads.byChannel,
		(state: ChannelThreadsRootState) => state.uiPrefs.unfolded,
	],
	(all, byId, byChannel, unfolded) => {
		const out: Record<string, readonly ThreadSummary[]> = {};
		for (const key of unfolded) {
			const channelId = unfoldedSpaceId(key);
			out[channelId] = shownThreads(channelId, byChannel[channelId], all, byId);
		}
		return out as Readonly<Record<string, readonly ThreadSummary[]>>;
	},
);

/** Whether the sidebar has loaded a channel's threads yet. */
export const selectChannelThreadsLoaded = (
	state: ChannelThreadsRootState,
	channelId: string,
): boolean => channelId in state.channelThreads.byChannel;

/**
 * Whether a thread listed for the channel is not known to the threads projection: an event named a thread (your reply
 * in an older one) that was never loaded, so the list is read again to bring it.
 */
export const selectHasUnknownListedThread = (
	state: ChannelThreadsRootState,
	channelId: string,
): boolean =>
	(state.channelThreads.byChannel[channelId]?.ids ?? [])
		.slice(0, SHOWN_THREADS)
		.some((id) => state.threads.entities[id] === undefined);
