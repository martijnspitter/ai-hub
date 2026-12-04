import { useMemo } from "react";
import { useSelector } from "react-redux";
import {
	type ProfilesRootState,
	selectAgentDirectory,
	selectAgentProfile,
	selectMyAgentId,
	selectProfileDraft,
} from "../store/profiles.slice";
import type { AgentFilter, AgentProfile, ProfileDraft } from "../types/profiles.types";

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

/** The agents directory as last read (profiles in order) with the filter it answered; null before the first read. */
export function useAgentDirectoryRepository(): {
	readonly filter: AgentFilter;
	readonly agents: AgentProfile[];
} | null {
	const directory = useSelector(selectAgentDirectory);
	const profiles = useSelector((state: ProfilesRootState) => state.profiles.profiles);
	return useMemo(
		() =>
			directory
				? {
						filter: directory.filter,
						agents: directory.agents.flatMap((id) => (profiles[id] ? [profiles[id]] : [])),
					}
				: null,
		[directory, profiles],
	);
}
