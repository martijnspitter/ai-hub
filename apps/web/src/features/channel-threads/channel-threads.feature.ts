import { defineFeature } from "@/core/di/feature";
import { channelThreadsActions } from "./actions/channel-threads.action";
import { channelThreadsReducer } from "./store/channel-threads.slice";
import { channelThreadsEventTypes } from "./store/channel-threads-events";

/** The feature, as `app/features.ts` lists it: a channel in the sidebar unfolds into its threads (#553). */
export const channelThreadsFeature = defineFeature({
	name: "channel-threads",
	reducers: { channelThreads: channelThreadsReducer },
	eventTypes: channelThreadsEventTypes,
	actions: [...channelThreadsActions],
});
