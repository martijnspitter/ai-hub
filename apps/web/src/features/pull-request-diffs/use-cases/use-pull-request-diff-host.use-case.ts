import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useLayoutRepository } from "@/core/repositories/use-layout.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import type { PullRequestDiffThread } from "../types/pull-request-diff.types";

/**
 * The thread's pull request tags offer "View diff" (#445): the tag under the pointer or with focus is the context
 * `pull-request` (the thread, its path, the link, a phone or not), so `⌘K` offers `diff.viewPullRequest` for it. The
 * context ends when the pointer and focus leave the tag, and with the thread.
 */
export function usePullRequestDiffHost(thread: PullRequestDiffThread) {
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const { narrow } = useLayoutRepository();
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);
	return {
		viewModel: thread,
		handlers: {
			onSelect: (link: string | null) =>
				void actions.publish(
					scope,
					link === null ? [] : ["pull-request"],
					link === null
						? {}
						: {
								threadId: thread.threadId,
								threadPath: thread.threadPath,
								link,
								narrow: String(narrow),
							},
				),
		},
	};
}
