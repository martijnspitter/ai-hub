// Public surface of the thread overview: where a thread stands now, the sections of its panel (#390).

export { peopleOf, toThreadOverviewViewModel } from "./services/thread-overview.mapper";

export { threadOverviewFeature } from "./thread-overview.feature";
export type { ThreadOverview } from "./types/overview.types";
export { ThreadOverviewBodyView } from "./views/thread-overview-body.view";
export { ThreadReferenceStatesView } from "./views/thread-reference-states.view";
export { ThreadSidePanelView } from "./views/thread-side-panel.view";
