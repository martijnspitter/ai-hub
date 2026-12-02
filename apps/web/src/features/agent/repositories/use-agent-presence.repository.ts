import { useSelector } from "react-redux";
import { type AgentRootState, type PresenceEntry, selectPresence } from "../store/agent.slice";

/** An agent's presence as last read, if it was. */
export function useAgentPresenceRepository(agentId: string | null): PresenceEntry | undefined {
	return useSelector((state: AgentRootState) => selectPresence(state, agentId));
}
