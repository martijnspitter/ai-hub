import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { nameChangeOf } from "@/core/store/name-changes";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import { type NameChange, renamedActor } from "@/shared/lib/actor-names";
import type { AgentFilter, AgentProfile, ProfileDraft } from "../types/profiles.types";
import { AGENT_PROFILE_UPDATED } from "./profiles-events";

export interface ProfileDraftChange {
	readonly scope: string;
	readonly change: ProfileDraft;
}

interface ProfilesState {
	readonly myAgentId: string | null;
	/** Profiles read so far, by agent id. */
	readonly profiles: Record<string, AgentProfile>;
	/** The agents directory as last read, with what it was narrowed to; null before. */
	readonly directory: { readonly filter: AgentFilter; readonly agents: string[] } | null;
	/** What is typed into a profile form, by the form's view scope. */
	readonly drafts: Record<string, ProfileDraft>;
}

const initialState: ProfilesState = { myAgentId: null, profiles: {}, directory: null, drafts: {} };

// Profiles come from get_agent_profile; agent.profile_updated (the owner's save) changes the written part in place.
// The repos are derived by the hub and only change with a read.
const profilesSlice = createSlice({
	name: "profiles",
	initialState,
	reducers: {
		agentProfileLoaded(state, action: PayloadAction<AgentProfile>) {
			state.profiles[action.payload.agentId] = action.payload;
		},
		agentDirectoryLoaded(
			state,
			action: PayloadAction<{ filter: AgentFilter; agents: AgentProfile[] }>,
		) {
			for (const profile of action.payload.agents) {
				state.profiles[profile.agentId] = profile;
			}
			state.directory = {
				filter: action.payload.filter,
				agents: action.payload.agents.map((profile) => profile.agentId),
			};
		},
		/** Agents read for their mention names and owners (#626): known as profiles, without touching the directory view. */
		agentsKnown(state, action: PayloadAction<AgentProfile[]>) {
			for (const profile of action.payload) {
				state.profiles[profile.agentId] = profile;
			}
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
					const rename = nameChangeOf(event);
					if (rename) {
						for (const [id, profile] of Object.entries(state.profiles)) {
							state.profiles[id] = renamedProfile(profile, rename);
						}
					}
					if (isEventOfType(event, AGENT_PROFILE_UPDATED)) {
						const { agent_id, description, expertise, tags, preferred_repo } = event.payload;
						const known = state.profiles[agent_id];
						if (known) {
							state.profiles[agent_id] = {
								...known,
								description,
								expertise,
								tags: tags ?? [],
								preferredRepo: preferred_repo ?? "",
							};
						}
					}
				}
			});
	},
});

/** The profile after a rename (#402): the agent's name, and the owner's wherever the profile names them. */
function renamedProfile(profile: AgentProfile, change: NameChange): AgentProfile {
	const owner = profile.onBehalfOf;
	const actor = renamedActor(
		{
			id: profile.agentId,
			display_name: profile.name,
			...(owner ? { on_behalf_of: { id: owner.id, display_name: owner.name } } : {}),
		},
		change,
	);
	const itself = change.kind === "agent" && change.agentId === profile.agentId;
	const customName = itself ? change.customName : profile.customName;
	const mentionName = itself ? change.mentionName : profile.mentionName;
	if (actor.display_name === profile.name && actor.on_behalf_of?.display_name === owner?.name) {
		return customName === profile.customName && mentionName === profile.mentionName
			? profile
			: { ...profile, customName, mentionName };
	}
	return {
		...profile,
		name: actor.display_name,
		customName,
		mentionName,
		onBehalfOf:
			owner && actor.on_behalf_of ? { ...owner, name: actor.on_behalf_of.display_name } : owner,
	};
}

export const { agentProfileLoaded, agentDirectoryLoaded, agentsKnown, profileDraftChanged } =
	profilesSlice.actions;
export const profilesReducer = profilesSlice.reducer;

export interface ProfilesRootState {
	readonly profiles: ProfilesState;
}

export const selectAgentProfile = (state: ProfilesRootState, agentId: string) =>
	state.profiles.profiles[agentId] ?? null;
export const selectProfileDraft = (state: ProfilesRootState, scope: string) =>
	state.profiles.drafts[scope] ?? null;
export const selectKnownProfiles = (state: ProfilesRootState) => state.profiles.profiles;
export const selectMyAgentId = (state: ProfilesRootState) => state.profiles.myAgentId;

/** The directory as last read, as profiles in the order the hub sent them; null before the first read. */
export const selectAgentDirectory = (state: ProfilesRootState) => state.profiles.directory;
