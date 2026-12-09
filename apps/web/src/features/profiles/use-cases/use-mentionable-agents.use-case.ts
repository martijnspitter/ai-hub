import { useMemo } from "react";
import { useKnownProfilesRepository } from "../repositories/use-profiles.repository";
import { toMentionableAgents } from "../services/mentions.mapper";

/** The agents that can be named in a mention: with their mention names and owners (#626). */
export function useMentionableAgents() {
	const profiles = useKnownProfilesRepository();
	return useMemo(() => toMentionableAgents(Object.values(profiles)), [profiles]);
}
