import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useLayoutRepository } from "@/core/repositories/use-layout.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import type { ReferenceTagDiffTarget } from "@/shared/ui/reference-tag";
import type { PullRequestDiffThread } from "../types/pull-request-diff.types";

/**
 * The thread's pull request and commit tags offer "View diff" (#445, #850): the tag under the pointer or with focus is the
 * context `pull-request` or `commit` (the thread, its path, the link, a phone or not), so `⌘K` offers
 * `pullRequest.viewDiff` or `commit.viewDiff` for it. The context ends when the pointer and focus leave the tag, and with
 * the thread.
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
			onSelect: (target: ReferenceTagDiffTarget | null) =>
				void actions.publish(
					scope,
					target === null ? [] : [target.kind === "commit" ? "commit" : "pull-request"],
					target === null
						? {}
						: {
								threadId: thread.threadId,
								threadPath: thread.threadPath,
								link: target.link,
								narrow: String(narrow),
							},
				),
		},
	};
}
