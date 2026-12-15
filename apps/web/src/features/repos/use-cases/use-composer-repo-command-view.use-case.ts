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
 * The items of the command centre's `repos.composer` view (#522): the same repos, for the thread the New thread form behind
 * the command centre starts (#769: the `newThreadChannel` it published and `composerRepo`, the repo it would post with).
 * Leaving the view ends the scope.
 */
export function useComposerRepoCommandView(): CommandViewData {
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
		current: data.composerRepo ?? "",
		target: { kind: "newThread", channel: data.newThreadChannel ?? "" },
		state: status === "failed" ? "failed" : status === "done" ? "ready" : "loading",
	});
}
