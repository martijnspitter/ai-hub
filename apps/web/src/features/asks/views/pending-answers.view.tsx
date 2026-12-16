import { translate } from "@/core/i18n/translate";
import { Toast } from "@/shared/ui/toast";
import { usePendingAnswers } from "../use-cases/use-pending-answers.use-case";

/** One toast (an `li`, so render it inside the toast region) per answer that can still be undone. */
export function PendingAnswersView() {
	const { viewModel, handlers } = usePendingAnswers();
	return (
		<>
			{viewModel.items.map((item) => (
				<li key={item.askId}>
					<Toast
						tone="success"
						title={item.title}
						hint={translate("pendingAnswer.hint")}
						action={{
							label: translate("pendingAnswer.undo"),
							onAction: () => handlers.onUndo(item.askId),
						}}
						dismissLabel={translate("pendingAnswer.close")}
						onDismiss={() => handlers.onClose(item.askId)}
					/>
				</li>
			))}
		</>
	);
}
