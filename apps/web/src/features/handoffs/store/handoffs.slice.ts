import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import type { HandoffAgent, HandoffDraft } from "../types/handoffs.types";

export interface HandoffDraftChange {
	/** The thread the handoff is for: one form per thread. */
	readonly threadId: string;
	readonly change: HandoffDraft;
}

export interface HandoffsState {
	readonly me: { readonly userId: string; readonly agentId: string } | null;
	/** The agents last read (`list_agents`); null before the first read. */
	readonly agents: HandoffAgent[] | null;
	/** What is typed into a handoff form, by thread. */
	readonly drafts: Record<string, HandoffDraft>;
}

const initialState: HandoffsState = { me: null, agents: null, drafts: {} };

// The agents come from list_agents (not event-sourced, so the response is stored); the form's draft is closed (and
// forgotten) by the form itself. A handoff itself is only ever seen as its card, which the chat feature projects.
const handoffsSlice = createSlice({
	name: "handoffs",
	initialState,
	reducers: {
		handoffAgentsLoaded(state, action: PayloadAction<HandoffAgent[]>) {
			state.agents = action.payload;
		},
		handoffDraftChanged(state, action: PayloadAction<HandoffDraftChange>) {
			const { threadId, change } = action.payload;
			state.drafts[threadId] = { ...state.drafts[threadId], ...change };
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(signedOut, () => initialState)
			.addCase(bootstrapReceived, (state, action) => {
				state.me = { userId: action.payload.me.user.id, agentId: action.payload.me.agent.id };
			});
	},
});

export const { handoffAgentsLoaded, handoffDraftChanged } = handoffsSlice.actions;
export const handoffsReducer = handoffsSlice.reducer;

export interface HandoffsRootState {
	readonly handoffs: HandoffsState;
}

export const selectHandoffAgents = (state: HandoffsRootState) => state.handoffs.agents;
export const selectHandoffMe = (state: HandoffsRootState) => state.handoffs.me;
export const selectHandoffDraft = (state: HandoffsRootState, threadId: string) =>
	state.handoffs.drafts[threadId] ?? null;
