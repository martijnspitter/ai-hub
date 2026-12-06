// Public surface of the thread overview: where a thread stands now, the sections of its panel (#390).

export { toThreadOverviewViewModel } from "./services/thread-overview.mapper";
export {
	type ThreadOverviewRootState,
	threadOverviewReducer,
} from "./store/thread-overview.slice";
export { threadOverviewEventTypes } from "./store/thread-overview-events";
export { registerThreadOverviewFeature } from "./thread-overview.feature";
export type { ThreadOverview, ThreadOverviewViewModel } from "./types/overview.types";
export { ThreadOverviewView } from "./views/thread-overview.view";
export { type OverviewHandlers, ThreadOverviewBodyView } from "./views/thread-overview-body.view";
