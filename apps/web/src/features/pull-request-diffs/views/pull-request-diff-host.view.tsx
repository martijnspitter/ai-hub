import type { ReactNode } from "react";
import { ReferenceTagActionProvider } from "@/shared/ui/reference-tag";
import { usePullRequestDiffHost } from "../use-cases/use-pull-request-diff-host.use-case";
import { PullRequestDiffActionView } from "./pull-request-diff-action.view";

/**
 * Every pull request tag below it (in a thread's messages, its event lines, its command results, and the Overview's
 * Links) ends in "View diff" (#445): the diff of that pull request, read from the GitHub connection and opened in the
 * panel; so does a commit's tag (#850). `threadPath` is where the panel opens.
 */
export function PullRequestDiffHostView({
	threadId,
	threadPath,
	children,
}: {
	threadId: string;
	threadPath: string;
	children: ReactNode;
}) {
	const { viewModel, handlers } = usePullRequestDiffHost({ threadId, threadPath });
	return (
		<ReferenceTagActionProvider
			actions={{
				render: (target) => <PullRequestDiffActionView thread={viewModel} target={target} />,
				select: handlers.onSelect,
			}}
		>
			{children}
		</ReferenceTagActionProvider>
	);
}
