import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import { compareTimestamps } from "@/shared/lib/timestamps";
import type {
	AgentPresence,
	AgentSession,
	Presence,
	Runner,
	WakeGrant,
} from "../types/agent.types";
import {
	RUNNER_INVENTORY_REPORTED,
	RUNNER_KEEP_AWAKE_SET,
	RUNNER_KEEPING_AWAKE_CHANGED,
	RUNNER_PRESENCE_CHANGED,
	RUNNER_REGISTERED,
	RUNNER_REVOKED,
	THREAD_SESSION_ACTED_BEFORE_SAYING,
	THREAD_SESSION_HELD,
	THREAD_SESSION_RELEASED,
	THREAD_SESSION_STARTED,
	WAKE_GRANT_CREATED,
	WAKE_GRANT_REVOKED,
} from "./agent-events";

/** An agent's presence as last read, and whether a runner's change since means it must be read again. */
/** The isolation a runner reported: an unknown or absent one reads as none. */
function isolationName(reported: string | undefined): "none" | "nono" | "srt" {
	return reported === "nono" || reported === "srt" ? reported : "none";
}

export interface PresenceEntry {
	readonly presence: Presence;
	readonly since: string | null;
	readonly stale: boolean;
}

interface AgentState {
	readonly myAgentId: string | null;
	/** By agent id. An agent's presence is the best of its runners', which only the hub knows for others' agents. */
	readonly presence: Record<string, PresenceEntry>;
	/** Your agent's runners by id; null until listed. */
	readonly runners: Record<string, Runner> | null;
	/**
	 * An event since they were listed changed what the hub derives per runner (its health, when it was last seen), which no
	 * event carries: read them again (#813).
	 */
	readonly runnersStale: boolean;
	/** Your agent's thread sessions by id; null until listed. */
	readonly sessions: Record<string, AgentSession> | null;
	/** Your thread grants by id (#156); null until listed. */
	readonly grants: Record<string, WakeGrant> | null;
	/** A grant was made since they were listed: read them again (the event names the sender only by id). */
	readonly grantsStale: boolean;
}

const initialState: AgentState = {
	myAgentId: null,
	presence: {},
	runners: null,
	runnersStale: false,
	sessions: null,
	grants: null,
	grantsStale: false,
};

// Projects runner.*, thread_session.* and wake.grant_* events (ADR-0018). A runner's presence change marks its agent's presence
// stale: the agent's presence is the best of all its runners', so it is read again rather than guessed.
const agentSlice = createSlice({
	name: "agent",
	initialState,
	reducers: {
		agentPresenceReceived(state, action: PayloadAction<AgentPresence>) {
			const { agentId, presence, since } = action.payload;
			state.presence[agentId] = { presence, since, stale: false };
		},
		runnersLoaded(state, action: PayloadAction<readonly Runner[]>) {
			const runners: Record<string, Runner> = {};
			for (const r of action.payload) {
				const known = state.runners?.[r.id];
				// A presence event that overtook the list wins for what it carries; the hub's verdict is only in the list.
				runners[r.id] =
					known && compareTimestamps(known.presenceChangedAt, r.presenceChangedAt) > 0
						? {
								...known,
								version: r.version,
								healthy: r.healthy,
								checks: r.checks,
								lastSeenAt: r.lastSeenAt,
							}
						: r;
			}
			state.runners = runners;
			state.runnersStale = false;
		},
		wakeGrantsLoaded(state, action: PayloadAction<readonly WakeGrant[]>) {
			state.grants = Object.fromEntries(action.payload.map((g) => [g.id, g]));
			state.grantsStale = false;
		},
		threadSessionsLoaded(state, action: PayloadAction<readonly AgentSession[]>) {
			const sessions: Record<string, AgentSession> = { ...(state.sessions ?? {}) };
			for (const s of action.payload) {
				const known = sessions[s.id];
				if (!known || compareTimestamps(known.updatedAt, s.updatedAt) <= 0) {
					sessions[s.id] = s;
				}
			}
			state.sessions = sessions;
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(signedOut, () => initialState)
			.addCase(bootstrapReceived, (state, action) => {
				state.myAgentId = action.payload.me.agent.id;
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					const at = event.occurred_at;
					if (isEventOfType(event, RUNNER_PRESENCE_CHANGED)) {
						const { runner_id, agent_id, presence } = event.payload;
						const known = state.presence[agent_id];
						if (known) {
							state.presence[agent_id] = { ...known, stale: true };
						}
						const runner = state.runners?.[runner_id];
						// Going offline is when it was last seen, and the hub says when.
						if (state.runners && runner) {
							state.runnersStale ||= presence === "offline";
							// Going offline releases the idle-sleep assertion.
							state.runners[runner_id] = {
								...runner,
								presence,
								presenceChangedAt: at,
								keepingAwake: presence === "offline" ? false : runner.keepingAwake,
							};
						}
					} else if (isEventOfType(event, RUNNER_REGISTERED)) {
						const { runner_id, agent_id, name } = event.payload;
						// A first runner ends "no runner": its agent's presence is read again.
						const known = state.presence[agent_id];
						if (known) {
							state.presence[agent_id] = { ...known, stale: true };
						}
						if (state.runners && agent_id === state.myAgentId) {
							state.runners[runner_id] = {
								id: runner_id,
								name,
								presence: "offline",
								presenceChangedAt: at,
								harnesses: [],
								repos: [],
								canServe: [],
								managedClonesBytes: 0,
								isolation: { name: "none", version: "" },
								keepAwake: false,
								keepingAwake: false,
								canOpenViews: [],
								version: "",
								healthy: false,
								checks: [],
								lastSeenAt: null,
							};
							state.runnersStale = true;
						}
					} else if (isEventOfType(event, RUNNER_INVENTORY_REPORTED)) {
						const {
							runner_id,
							harnesses,
							repos,
							isolation,
							isolation_version,
							can_serve,
							managed_clones_bytes,
							can_open_views,
						} = event.payload;
						const runner = state.runners?.[runner_id];
						// Its setup (version, checks) may have changed with the inventory, and the verdict on it is the hub's.
						if (state.runners && runner) {
							state.runnersStale = true;
							state.runners[runner_id] = {
								...runner,
								harnesses: [...(harnesses ?? [])],
								repos: [...(repos ?? [])],
								canServe: [...(can_serve ?? [])],
								managedClonesBytes: managed_clones_bytes ?? 0,
								canOpenViews: [...(can_open_views ?? [])],
								isolation: { name: isolationName(isolation), version: isolation_version ?? "" },
							};
						}
					} else if (isEventOfType(event, RUNNER_KEEP_AWAKE_SET)) {
						const runner = state.runners?.[event.payload.runner_id];
						if (state.runners && runner) {
							state.runners[runner.id] = { ...runner, keepAwake: event.payload.keep_awake };
						}
					} else if (isEventOfType(event, RUNNER_KEEPING_AWAKE_CHANGED)) {
						const runner = state.runners?.[event.payload.runner_id];
						if (state.runners && runner) {
							state.runners[runner.id] = { ...runner, keepingAwake: event.payload.keeping_awake };
						}
					} else if (isEventOfType(event, RUNNER_REVOKED)) {
						if (state.runners) {
							delete state.runners[event.payload.runner_id];
						}
						// The event doesn't name the agent, and its last runner may be gone ("no runner"): read them again.
						for (const [agentId, known] of Object.entries(state.presence)) {
							state.presence[agentId] = { ...known, stale: true };
						}
					} else if (isEventOfType(event, THREAD_SESSION_STARTED)) {
						const p = event.payload;
						if (state.sessions && p.agent_id === state.myAgentId) {
							state.sessions[p.session_id] = {
								id: p.session_id,
								agentId: p.agent_id,
								runnerId: p.runner_id ?? null,
								threadId: p.thread_id,
								harness: p.harness,
								mode: p.mode,
								state: "starting",
								holder: p.holder,
								heldUntil: p.held_until,
								repo: p.repo ?? null,
								note: null,
								actedBeforeSaying: null,
								createdAt: at,
								updatedAt: at,
							};
						}
					} else if (isEventOfType(event, THREAD_SESSION_HELD)) {
						const p = event.payload;
						const session = state.sessions?.[p.session_id];
						if (state.sessions && session) {
							state.sessions[p.session_id] = {
								...session,
								state: p.state,
								holder: p.holder,
								heldUntil: p.held_until,
								note: p.note ?? null,
								updatedAt: at,
							};
						}
					} else if (isEventOfType(event, THREAD_SESSION_ACTED_BEFORE_SAYING)) {
						// One more turn; the event names the tool and nothing else (ADR-0012). A session not listed yet is read with it.
						const p = event.payload;
						const session = state.sessions?.[p.session_id];
						if (state.sessions && session) {
							state.sessions[p.session_id] = {
								...session,
								actedBeforeSaying: {
									turns: (session.actedBeforeSaying?.turns ?? 0) + 1,
									tool: p.tool,
								},
							};
						}
					} else if (isEventOfType(event, WAKE_GRANT_CREATED)) {
						if (state.grants && event.payload.agent_id === state.myAgentId) {
							state.grantsStale = true;
						}
					} else if (isEventOfType(event, WAKE_GRANT_REVOKED)) {
						if (state.grants) {
							delete state.grants[event.payload.grant_id];
						}
					} else if (isEventOfType(event, THREAD_SESSION_RELEASED)) {
						const p = event.payload;
						const session = state.sessions?.[p.session_id];
						if (state.sessions && session) {
							state.sessions[p.session_id] = {
								...session,
								state: p.state,
								holder: null,
								heldUntil: null,
								note: null,
								updatedAt: at,
							};
						}
					}
				}
			});
	},
});

export const { agentPresenceReceived, runnersLoaded, threadSessionsLoaded, wakeGrantsLoaded } =
	agentSlice.actions;
export const agentReducer = agentSlice.reducer;

export interface AgentRootState {
	readonly agent: AgentState;
}

export const selectMyAgentId = (state: AgentRootState) => state.agent.myAgentId;
export const selectPresence = (state: AgentRootState, agentId: string | null) =>
	agentId ? state.agent.presence[agentId] : undefined;
export const selectRunners = (state: AgentRootState) => state.agent.runners;
export const selectRunnersStale = (state: AgentRootState) => state.agent.runnersStale;
export const selectSessions = (state: AgentRootState) => state.agent.sessions;
export const selectWakeGrants = (state: AgentRootState) => state.agent.grants;
export const selectWakeGrantsStale = (state: AgentRootState) => state.agent.grantsStale;
