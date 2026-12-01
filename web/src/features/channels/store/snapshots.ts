import { createAction } from "@reduxjs/toolkit";
import type { Channel, ChannelWithThreads, ThreadWithMessages } from "../types/channel.types";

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
