import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { useThreadCloseConfirmation } from "../use-cases/use-thread-close-confirmation.use-case";

/**
 * The open thread's confirmation (#584): closing or archiving it was refused because questions for you are still open.
 * "Close anyway" repeats the call and cancels them (the asker sees "closed without an answer"); "Keep it open" leaves
 * everything as it is. Mounted once beside the thread, with the open thread's id (null: a list is open): it also asks a
 * confirmation started in the command centre there, in its own view.
 */
export function ThreadCloseConfirmationView({ threadId }: { threadId: string | null }) {
	const { viewModel, handlers } = useThreadCloseConfirmation(threadId);
	if (!viewModel) {
		return null;
	}
	return (
		<section
			role="alert"
			aria-label={translate("threadLifecycle.confirm.label")}
			className="flex flex-col gap-2 border-line border-b bg-surface-sunken px-4 py-2 text-sm lg:px-6"
		>
			<p>{viewModel.message}</p>
			<ul className="flex list-disc flex-col gap-0.5 pl-4 text-ink-muted">
				{viewModel.questions.map((question) => (
					<li key={question}>{question}</li>
				))}
			</ul>
			<div className="flex flex-wrap gap-2">
				<Button onClick={handlers.onConfirm}>{viewModel.confirmLabel}</Button>
				<Button variant="ghost" onClick={handlers.onKeepOpen}>
					{viewModel.keepLabel}
				</Button>
			</div>
		</section>
	);
}
