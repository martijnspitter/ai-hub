// Public surface of the swarms feature: watching a swarm channel (read-only) and the agent's swarm settings.

export { swarmSettingsActions } from "./actions/swarm-settings.action";
export { swarmTabActions } from "./actions/swarm-tabs.action";
export { type SwarmsRootState, swarmsReducer } from "./store/swarms.slice";
export { swarmsEventTypes } from "./store/swarms-events";
export { registerSwarmsFeature } from "./swarms.feature";
export { SwarmChannelView } from "./views/swarm-channel.view";
export { SwarmListView } from "./views/swarm-list.view";
export { SwarmSettingsView } from "./views/swarm-settings.view";
