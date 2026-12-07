// Public surface of the thread overview: where a thread stands now, the sections of its panel (#390).

export { toThreadOverviewViewModel } from "./services/thread-overview.mapper";

export { threadOverviewFeature } from "./thread-overview.feature";
export type { ThreadOverview } from "./types/overview.types";
export { ThreadOverviewView } from "./views/thread-overview.view";
export { ThreadOverviewBodyView } from "./views/thread-overview-body.view";
