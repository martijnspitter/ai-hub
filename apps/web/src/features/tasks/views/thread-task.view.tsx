import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { useThreadTask } from "../use-cases/use-thread-task.use-case";

/** The state of the task a thread is, as a badge in the thread's header; nothing for a thread that isn't a task. */
export function ThreadTaskView({ threadId }: { threadId: string }) {
	const { viewModel } = useThreadTask(threadId);
	if (!viewModel.task) {
		return null;
	}
	return (
		<span className="inline-flex shrink-0 items-center gap-1.5">
			<span className="text-ink-muted text-sm">{translate("tasks.thread.label")}</span>
			<Badge tone={viewModel.task.tone}>{viewModel.task.status}</Badge>
		</span>
	);
}
