import { translate } from "@/core/i18n/translate";
import { ResultFrameView, WaitingSectionsView } from "@/features/command-results";
import { Button } from "@/shared/ui/button";
import { useThreadCommandRuns } from "../use-cases/use-thread-command-runs.use-case";

/**
 * Under a thread's messages, where the invocation line was (#752): each run of a command that declares an output and has
 * no result yet, as the result card's frame. Queued or running with its sections still empty; failed with its reason and
 * Run again. Once the agent posts the result, that message is the card and the frame leaves.
 */
export function ThreadCommandRunsView({ threadId }: { threadId: string }) {
	const { viewModel, handlers } = useThreadCommandRuns(threadId);
	if (viewModel.runs.length === 0) {
		return null;
	}
	return (
		<ul
			aria-label={translate("commandRuns.list")}
			aria-live="polite"
			className="flex flex-col gap-3 pb-4"
		>
			{viewModel.runs.map((run) => (
				<li key={run.result.key}>
					<ResultFrameView
						frame={run.result.frame}
						actions={
							run.runAgain && (
								<Button
									variant="ghost"
									className="px-2 py-1 text-xs"
									onClick={() => run.runAgain && handlers.onRunAgain(run.runAgain)}
								>
									{translate("commandResult.action.runAgain")}
								</Button>
							)
						}
					>
						{run.result.sections.length > 0 && (
							<WaitingSectionsView sections={run.result.sections} />
						)}
					</ResultFrameView>
				</li>
			))}
		</ul>
	);
}
