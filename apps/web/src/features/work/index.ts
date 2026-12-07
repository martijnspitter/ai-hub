// Public surface of the work feature: your work in progress at a glance, the home page.

export { subAgentActions } from "./actions/sub-agent.action";
export { workSessionActions } from "./actions/work-session.action";
export { type WorkRootState, workReducer } from "./store/work.slice";
export { workEventTypes } from "./store/work-events";
export { StopConfirmationView } from "./views/stop-confirmation.view";
export { SwarmsNavView } from "./views/swarms-nav.view";
export { WorkView } from "./views/work.view";
export {
	registerWorkFeature,
	sessionsToStopCommandView,
	subAgentsToStopCommandView,
} from "./work.feature";
