import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { paths } from "@/shared/lib/paths";
import { useAgentDirectoryRepository } from "../repositories/use-profiles.repository";
import { ProfilesServiceToken } from "../services/profiles.service";
import type { AgentFilter } from "../types/profiles.types";

/**
 * The agents directory (`/agents`): every active agent with its profile, optionally narrowed by `?expertise=` and
 * `?repo=` (the hub filters). Read when the page opens or the filter changes.
 */
export function useAgentDirectory(filter: AgentFilter) {
	const service = useInjected(ProfilesServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const directory = useAgentDirectoryRepository();
	const load = useLoadStatusRepository(scope, "directory");
	const { expertise, repo } = filter;

	useEffect(() => {
		void scopes.track(scope, "directory", () => service.loadDirectory({ expertise, repo }));
	}, [scopes, scope, service, expertise, repo]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	// What was read answers the filter in the URL, not an earlier one.
	const current = directory?.filter.expertise === expertise && directory.filter.repo === repo;
	const narrowedBy = [expertise, repo].filter((part) => part !== "").join(", ");
	return {
		viewModel: {
			status: directory && current ? ("ready" as const) : load,
			agents: (current ? (directory?.agents ?? []) : []).map((agent) => ({
				id: agent.agentId,
				href: paths.agentProfile(agent.agentId),
				name: agent.name,
				handle: translate("profiles.handle", { handle: agent.handle }),
				onBehalfOf: agent.onBehalfOf ? translate("profiles.onBehalfOf", agent.onBehalfOf) : null,
				expertise: [...agent.tags, ...agent.repos].join(" · "),
			})),
			narrowedBy: narrowedBy === "" ? null : translate("agents.narrowedBy", { filter: narrowedBy }),
			clearHref: paths.agents,
		},
	};
}
