import type { ReactNode } from "react";
import { PullRequestDiffHostView } from "@/features/pull-request-diffs";
import { ReferenceStatesProvider } from "@/shared/ui/reference-link";
import { useThreadReferenceStates } from "../use-cases/use-thread-reference-states.use-case";

/**
 * Shows what the hub knows of the thread's pull requests and issues as the tags of their links below it (#636, #729), and
 * ends each pull request's tag in "View diff" (#445), which opens the diff in the panel at `threadPath`.
 */
export function ThreadReferenceStatesView({
	threadId,
	threadPath,
	children,
}: {
	threadId: string;
	threadPath: string;
	children: ReactNode;
}) {
	return (
		<ReferenceStatesProvider states={useThreadReferenceStates(threadId)}>
			<PullRequestDiffHostView threadId={threadId} threadPath={threadPath}>
				{children}
			</PullRequestDiffHostView>
		</ReferenceStatesProvider>
	);
}
