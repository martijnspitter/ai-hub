import { useSelector } from "react-redux";
import {
	type ProfilesRootState,
	selectAgentProfile,
	selectMyAgentId,
	selectProfileDraft,
} from "../store/profiles.slice";
import type { AgentProfile, ProfileDraft } from "../types/profiles.types";

/** An agent's profile; null until read. */
export function useAgentProfileRepository(agentId: string): AgentProfile | null {
	return useSelector((state: ProfilesRootState) => selectAgentProfile(state, agentId));
}

/** What is typed into the profile form of this view scope; null before anything was typed. */
export function useProfileDraftRepository(scope: string): ProfileDraft | null {
	return useSelector((state: ProfilesRootState) => selectProfileDraft(state, scope));
}

/** Your agent's id (null before bootstrap). */
export function useMyAgentIdRepository(): string | null {
	return useSelector(selectMyAgentId);
}
