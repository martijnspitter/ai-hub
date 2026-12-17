import { useSelector } from "react-redux";
import { createSessionTailLookup, type SessionTailLookup } from "../services/session-tail.mapper";
import {
	selectMyAgentId,
	selectRunners,
	selectRunnersStale,
	selectSessions,
	selectWakeGrants,
	selectWakeGrantsStale,
} from "../store/agent.slice";
import type { AgentSession, Runner, WakeGrant } from "../types/agent.types";

/** Your agent's id (null before bootstrap). */
export function useMyAgentIdRepository(): string | null {
	return useSelector(selectMyAgentId);
}

/** Your agent's runners by id; null until listed. */
export function useRunnersRepository(): Readonly<Record<string, Runner>> | null {
	return useSelector(selectRunners);
}

/** Whether an event since they were listed means the runners must be read again (their health is the hub's). */
export function useRunnersStaleRepository(): boolean {
	return useSelector(selectRunnersStale);
}

/** Your agent's thread sessions by id; null until listed. */
export function useSessionsRepository(): Readonly<Record<string, AgentSession>> | null {
	return useSelector(selectSessions);
}

/** Your thread grants by id; null until listed. */
export function useWakeGrantsRepository(): Readonly<Record<string, WakeGrant>> | null {
	return useSelector(selectWakeGrants);
}

/** Whether a grant was made since your grants were listed, so they must be read again. */
export function useWakeGrantsStaleRepository(): boolean {
	return useSelector(selectWakeGrantsStale);
}

/** Which session lines may copy their terminal command (#413): your own agent's, with the runner's name when known. */
export function useSessionTailRepository(): SessionTailLookup {
	const myAgentId = useSelector(selectMyAgentId);
	const sessions = useSelector(selectSessions);
	const runners = useSelector(selectRunners);
	return createSessionTailLookup(myAgentId, sessions, runners);
}
