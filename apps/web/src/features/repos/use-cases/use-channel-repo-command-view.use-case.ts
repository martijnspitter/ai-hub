import { useEffect, useId } from "react";
import type { CommandViewData } from "@/core/actions/command-view";
import { useInjected } from "@/core/di/use-injected";
import { useActionContextRepository } from "@/core/repositories/use-action-context.repository";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useKnownReposRepository } from "../repositories/use-repos.repository";
import { toRepoViewData } from "../services/repos.mapper";
import { ReposServiceToken } from "../services/repos.service";

/**
 * The items of the command centre's `repos.channel` view (#522): the repos the hub knows, read when the view opens
 * (`list_agents`), with the channel's repo marked. The channel is the one open behind the command centre (its published
 * `channelId` and `channelRepo`). Leaving the view ends the scope.
 */
export function useChannelRepoCommandView(): CommandViewData {
	const service = useInjected(ReposServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const known = useKnownReposRepository();
	const { data } = useActionContextRepository();
	const status = useRequestStatusRepository(scope, "repos");

	useEffect(() => {
		void scopes.track(scope, "repos", () => service.loadKnownRepos());
		return () => void scopes.end(scope);
	}, [service, scopes, scope]);

	return toRepoViewData({
		known,
		current: data.channelRepo ?? "",
		target: { kind: "channel", channelId: data.channelId ?? "" },
		state: status === "failed" ? "failed" : status === "done" ? "ready" : "loading",
	});
}
