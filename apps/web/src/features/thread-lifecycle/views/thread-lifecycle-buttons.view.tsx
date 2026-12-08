import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { IconButton } from "@/shared/ui/icon-button";
import { useThreadLifecycleButtons } from "../use-cases/use-thread-lifecycle-buttons.use-case";

/** The thread header's Close (an open thread, `x`) and Archive (any thread that is not archived yet, `shift+E`). */
export function ThreadLifecycleButtonsView({
	threadId,
	state,
}: {
	threadId: string;
	state: string;
}) {
	const { viewModel, handlers } = useThreadLifecycleButtons(threadId, state);
	return (
		<>
			{viewModel.canClose && (
				<Button
					variant="ghost"
					className="shrink-0"
					title={translate("thread.closeAction.hint")}
					onClick={handlers.onClose}
				>
					{translate("thread.closeAction")}
				</Button>
			)}
			{viewModel.canArchive && (
				<IconButton
					icon="archive"
					label={translate("threadLifecycle.archive")}
					hint={translate("threadLifecycle.archive.hint")}
					onClick={handlers.onArchive}
				/>
			)}
		</>
	);
}
