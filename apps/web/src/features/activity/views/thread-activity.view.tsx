import { translate } from "@/core/i18n/translate";
import { ThreadCommandRunsView } from "@/features/command-runs";
import { ThreadInvocationsView } from "@/features/extensions";
import { useThreadActivity } from "../use-cases/use-thread-activity.use-case";
import { ActivityLineView } from "./activity-line.view";

/**
 * Under a thread's last message, where the reply will appear: who is about to answer and what they are doing, until
 * the reply arrives (#279), and where the commands run in it are (#668; a command with an output as its result card's frame, #752). Nothing when nobody is. `onTryAgain` is the thread's: it asks the agent again in the thread.
 */
export function ThreadActivityView({
	threadId,
	myMessageIds,
	onTryAgain,
}: {
	threadId: string;
	/** Ids of the messages I posted here: they tell "your message is next" from someone else's. */
	myMessageIds: ReadonlySet<string>;
	onTryAgain: (handle: string) => void;
}) {
	const { viewModel } = useThreadActivity(threadId, myMessageIds);
	return (
		<>
			{viewModel.lines.length > 0 && (
				<ul
					aria-label={translate("activity.list")}
					aria-live="polite"
					className="flex flex-col gap-1 pb-4"
				>
					{viewModel.lines.map((line) => (
						<ActivityLineView key={line.id} line={line} onTryAgain={onTryAgain} />
					))}
					{viewModel.more && <li className="text-ink-muted text-sm">{viewModel.more}</li>}
				</ul>
			)}
			<ThreadInvocationsView threadId={threadId} />
			<ThreadCommandRunsView threadId={threadId} />
		</>
	);
}
