import { createSelector, createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { ActivityState, AgentActivity, ThreadActivitySnapshot } from "../types/activity.types";
import { THREAD_AGENT_ACTIVITY_CHANGED } from "./activity-events";

interface ActivityStateSlice {
	/** What agents are doing in a thread, by thread id; oldest first. Only threads someone looked at or heard of. */
	readonly byThread: Record<string, readonly AgentActivity[]>;
}

const initialState: ActivityStateSlice = { byThread: {} };

const states: ReadonlySet<string> = new Set<ActivityState>([
	"queued",
	"needs_approval",
	"starting",
	"working",
	"waiting",
	"failed",
]);

// `get_thread_activity` seeds a thread's agents; `thread.agent_activity_changed` carries an agent's whole state, so a
// reducer applies it by itself: a state we know replaces the agent's line, anything else (idle) removes it. An unknown
// state is ignored, so a newer hub's states don't show wrongly (ADR-0032).
const activitySlice = createSlice({
	name: "activity",
	initialState,
	reducers: {
		threadActivityLoaded(state, action: PayloadAction<ThreadActivitySnapshot>) {
			if (action.payload.agents.length === 0) {
				delete state.byThread[action.payload.threadId];
			} else {
				state.byThread[action.payload.threadId] = [...action.payload.agents];
			}
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(signedOut, () => initialState)
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (!isEventOfType(event, THREAD_AGENT_ACTIVITY_CHANGED)) {
						continue;
					}
					const p = event.payload;
					const others = (state.byThread[p.thread_id] ?? []).filter(
						(a) => a.agentId !== p.agent_id,
					);
					if (states.has(p.state)) {
						others.push({
							agentId: p.agent_id,
							handle: p.agent_handle,
							name: p.agent_name,
							ownerName: p.owner_name ?? null,
							state: p.state as ActivityState,
							runnerOffline: p.runner_offline ?? false,
							askId: p.ask_id ?? null,
							since: p.since,
							queuedCount: p.queued_count ?? 0,
							queuedMessageIds: [...(p.queued_message_ids ?? [])],
						});
						others.sort((a, b) => (a.since < b.since ? -1 : a.since > b.since ? 1 : 0));
					}
					if (others.length === 0) {
						delete state.byThread[p.thread_id];
					} else {
						state.byThread[p.thread_id] = others;
					}
				}
			});
	},
});

export const { threadActivityLoaded } = activitySlice.actions;
export const activityReducer = activitySlice.reducer;

export interface ActivityRootState {
	readonly activity: ActivityStateSlice;
}

export const selectThreadActivity = (state: ActivityRootState, threadId: string) =>
	state.activity.byThread[threadId];

/** The threads where an agent is at work (starting or working, #553): the sidebar's working mark. */
export const selectWorkingThreads = createSelector(
	[(state: ActivityRootState) => state.activity.byThread],
	(byThread) => {
		const out: Record<string, true> = {};
		for (const [threadId, agents] of Object.entries(byThread)) {
			if (agents.some((a) => a.state === "working" || a.state === "starting")) {
				out[threadId] = true;
			}
		}
		return out as Readonly<Record<string, true>>;
	},
);
