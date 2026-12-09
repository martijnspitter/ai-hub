import { useEffect, useMemo } from "react";
import { useInjected } from "@/core/di/use-injected";
import { mentionIdResolver, mentionResolver } from "../services/mentions.mapper";
import { ProfilesServiceToken } from "../services/profiles.service";
import { useMentionableAgents } from "./use-mentionable-agents.use-case";

/** Reads the agents once (#626) and gives chips how to tell whose agent a mention names. */
export function useMentionDirectory() {
	const service = useInjected(ProfilesServiceToken);
	const agents = useMentionableAgents();
	useEffect(() => {
		void service.loadMentionable();
	}, [service]);
	return {
		viewModel: {
			resolve: useMemo(() => mentionResolver(agents), [agents]),
			resolveId: useMemo(() => mentionIdResolver(agents), [agents]),
		},
	};
}
