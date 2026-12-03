import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { AgentProfile, ProfileDraft } from "../types/profiles.types";
import { AGENT_PROFILE_UPDATED, type AgentProfileUpdatedPayload } from "./profiles-events";

export interface ProfileDraftChange {
	readonly scope: string;
	readonly change: ProfileDraft;
}

export interface ProfilesState {
	readonly myAgentId: string | null;
	/** Profiles read so far, by agent id. */
	readonly profiles: Record<string, AgentProfile>;
	/** What is typed into a profile form, by the form's view scope. */
	readonly drafts: Record<string, ProfileDraft>;
}

const initialState: ProfilesState = { myAgentId: null, profiles: {}, drafts: {} };

// Profiles come from get_agent_profile; agent.profile_updated (the owner's save) changes the written part in place.
// The repos are derived by the hub and only change with a read.
const profilesSlice = createSlice({
	name: "profiles",
	initialState,
	reducers: {
		agentProfileLoaded(state, action: PayloadAction<AgentProfile>) {
			state.profiles[action.payload.agentId] = action.payload;
		},
		profileDraftChanged(state, action: PayloadAction<ProfileDraftChange>) {
			const { scope, change } = action.payload;
			state.drafts[scope] = { ...state.drafts[scope], ...change };
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(signedOut, () => initialState)
			.addCase(bootstrapReceived, (state, action) => {
				state.myAgentId = action.payload.me.agent.id;
			})
			.addCase(viewScopeEnded, (state, action) => {
				delete state.drafts[action.payload];
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (isEventOfType<AgentProfileUpdatedPayload>(event, AGENT_PROFILE_UPDATED)) {
						const { agent_id, description, expertise, tags } = event.payload;
						const known = state.profiles[agent_id];
						if (known) {
							state.profiles[agent_id] = { ...known, description, expertise, tags };
						}
					}
				}
			});
	},
});

export const { agentProfileLoaded, profileDraftChanged } = profilesSlice.actions;
export const profilesReducer = profilesSlice.reducer;

export interface ProfilesRootState {
	readonly profiles: ProfilesState;
}

export const selectAgentProfile = (state: ProfilesRootState, agentId: string) =>
	state.profiles.profiles[agentId] ?? null;
export const selectProfileDraft = (state: ProfilesRootState, scope: string) =>
	state.profiles.drafts[scope] ?? null;
export const selectMyAgentId = (state: ProfilesRootState) => state.profiles.myAgentId;
