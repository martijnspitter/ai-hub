// Public surface of the handoffs feature: the action that asks another person's agent to take on work from a thread.
// The handoff itself shows as the hub's handoff@1 card, which the chat feature draws.

export { handoffActions } from "./actions/handoff.action";
export { handoffAgentCommandView, registerHandoffsFeature } from "./handoffs.feature";
export { type HandoffsRootState, handoffsReducer } from "./store/handoffs.slice";
export { HandoffRequestView } from "./views/handoff-request.view";
