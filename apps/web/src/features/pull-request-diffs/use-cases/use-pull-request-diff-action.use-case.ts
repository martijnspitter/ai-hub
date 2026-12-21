import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useLayoutRepository } from "@/core/repositories/use-layout.repository";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import type { ReferenceTagDiffTarget } from "@/shared/ui/reference-tag";
import type {
	PullRequestDiffActionHandlers,
	PullRequestDiffActionViewModel,
	PullRequestDiffThread,
} from "../types/pull-request-diff.types";

const request = "view";

/** The action that opens the diff of what the tag is: a pull request's or a commit's (#850). */
const actionIds = { pull: "pullRequest.viewDiff", commit: "commit.viewDiff" } as const;

/**
 * "View diff" on one pull request's or commit's tag (#445, #850): runs `pullRequest.viewDiff` or `commit.viewDiff`, tracked
 * as a request of this button so it shows its pending state while the hub reads the diff (the first open can take a few
 * seconds). The hub's refusal is a notice with its hint; success opens the diff (then-open).
 */
export function usePullRequestDiffAction(
	thread: PullRequestDiffThread,
	target: ReferenceTagDiffTarget,
): { viewModel: PullRequestDiffActionViewModel; handlers: PullRequestDiffActionHandlers } {
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const { narrow } = useLayoutRepository();
	const status = useRequestStatusRepository(scope, request);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);
	return {
		viewModel: { label: translate("pullRequestDiffs.viewDiff"), pending: status === "pending" },
		handlers: {
			onView: () =>
				void scopes.track(scope, request, () =>
					actions.request(
						actionIds[target.kind],
						contextOf({
							threadId: thread.threadId,
							threadPath: thread.threadPath,
							link: target.link,
							narrow: String(narrow),
						}),
					),
				),
		},
	};
}
