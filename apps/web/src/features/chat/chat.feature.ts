import { defineFeature } from "@/core/di/feature";
import { channelListActions } from "./actions/channel-list.action";

/** The feature, as `app/features.ts` lists it: the page of a channel or direct conversation. */
export const chatFeature = defineFeature({
	name: "chat",
	actions: [...channelListActions],
});
