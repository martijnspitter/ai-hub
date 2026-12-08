// Public surface of the activity feature: what agents are doing in a thread, under its last message (#279).

export { activityFeature } from "./activity.feature";
export { useWorkingThreadsRepository } from "./repositories/use-working-threads.repository";
export { ActivityServiceToken } from "./services/activity.service";
export { toActivityIndicator, toActivityLines } from "./services/activity-indicator.mapper";

export type { AgentActivity } from "./types/activity.types";
export { ActivityLineView } from "./views/activity-line.view";
export { ThreadActivityView } from "./views/thread-activity.view";
