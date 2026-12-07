// Public surface of the agent feature: agents' presence and your agent's cockpit (runners, sessions).
export { grantActions } from "./actions/grant.action";
export { sessionTailActions } from "./actions/session-tail.action";
export { grantsCommandView, registerAgentFeature } from "./agent.feature";
export { useSessionTailRepository } from "./repositories/use-cockpit.repository";
export { AgentServiceToken } from "./services/agent.service";
export type { SessionTail, SessionTailLookup } from "./services/session-tail.mapper";
export { type AgentRootState, agentReducer } from "./store/agent.slice";
export { agentEventTypes } from "./store/agent-events";
export { AgentCockpitView } from "./views/agent-cockpit.view";
export { AgentPresenceView } from "./views/agent-presence.view";
