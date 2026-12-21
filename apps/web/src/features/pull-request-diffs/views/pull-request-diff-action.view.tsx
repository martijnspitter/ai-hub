import { ReferenceTagAction } from "@/shared/ui/reference-tag-action";
import type {
	PullRequestDiffActionHandlers,
	PullRequestDiffActionViewModel,
	PullRequestDiffThread,
} from "../types/pull-request-diff.types";
import { usePullRequestDiffAction } from "../use-cases/use-pull-request-diff-action.use-case";

/** The button, pure over its view model: the workshop draws it with samples. */
export function PullRequestDiffActionBodyView({
	viewModel,
	handlers,
}: {
	viewModel: PullRequestDiffActionViewModel;
	handlers: PullRequestDiffActionHandlers;
}) {
	return (
		<ReferenceTagAction
			icon="diff"
			label={viewModel.label}
			pending={viewModel.pending}
			onClick={handlers.onView}
		/>
	);
}

/** "View diff" at the end of one pull request's tag. */
export function PullRequestDiffActionView({
	thread,
	link,
}: {
	thread: PullRequestDiffThread;
	link: string;
}) {
	const { viewModel, handlers } = usePullRequestDiffAction(thread, link);
	return <PullRequestDiffActionBodyView viewModel={viewModel} handlers={handlers} />;
}
