// Public surface of the activity feature: what agents are doing in a thread, under its last message (#279).

export { registerActivityFeature } from "./activity.feature";
export { toActivityIndicator, toActivityLines } from "./services/activity-indicator.mapper";
export { type ActivityRootState, activityReducer } from "./store/activity.slice";
export { activityEventTypes } from "./store/activity-events";
export type { AgentActivity, IndicatorLineViewModel } from "./types/activity.types";
export { ActivityLineView } from "./views/activity-line.view";
export { ThreadActivityView } from "./views/thread-activity.view";
