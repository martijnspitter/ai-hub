import { useSelector } from "react-redux";
import { selectMyAgentId, selectRunners, selectSessions } from "../store/agent.slice";
import type { AgentSession, Runner } from "../types/agent.types";

/** Your agent's id (null before bootstrap). */
export function useMyAgentIdRepository(): string | null {
	return useSelector(selectMyAgentId);
}

/** Your agent's runners by id; null until listed. */
export function useRunnersRepository(): Readonly<Record<string, Runner>> | null {
	return useSelector(selectRunners);
}

/** Your agent's thread sessions by id; null until listed. */
export function useSessionsRepository(): Readonly<Record<string, AgentSession>> | null {
	return useSelector(selectSessions);
}
