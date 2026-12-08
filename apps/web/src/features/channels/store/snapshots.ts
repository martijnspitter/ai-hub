import { createAction } from "@reduxjs/toolkit";
import type {
	Channel,
	ChannelWithThreads,
	SidebarThreads,
	ThreadSummary,
	ThreadsPage,
	ThreadWithMessages,
} from "../types/channel.types";

// History reads seed the projections; the event stream keeps them live from there (ADR-0018). Each slice merges a
// snapshot with what events already brought, since a snapshot can be older than an event that overtook it.

/** `list_channels` answered. */
export const channelsLoaded = createAction<readonly Channel[]>("channels/channelsLoaded");

/** `get_channel` + `list_threads` answered. */
export const channelThreadsLoaded = createAction<ChannelWithThreads>(
	"channels/channelThreadsLoaded",
);

/** `get_thread` answered. */
export const threadLoaded = createAction<ThreadWithMessages>("channels/threadLoaded");

/** `list_direct_conversation_threads` answered: the first page of a direct conversation's threads. */
export const spaceThreadsLoaded = createAction<ThreadsPage>("channels/spaceThreadsLoaded");

/** `list_threads` or `list_direct_conversation_threads` with a cursor answered: a page of older threads. */
export const olderThreadsLoaded = createAction<ThreadsPage>("channels/olderThreadsLoaded");

/** `list_threads` with `archived=true` answered: a space's archived threads (the "Archived" filter). */
export const archivedThreadsLoaded = createAction<{ readonly threads: readonly ThreadSummary[] }>(
	"channels/archivedThreadsLoaded",
);

/** `list_threads` for the sidebar answered (#553): the threads shown under a channel, and whose they are. */
export const sidebarThreadsLoaded = createAction<SidebarThreads & { readonly channelId: string }>(
	"channels/sidebarThreadsLoaded",
);
