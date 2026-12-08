import type { CommandViewItem } from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";
import { useCloseConfirmDetail } from "../use-cases/use-close-confirm-detail.use-case";

/** The `thread.closeConfirm` view's detail pane: the open questions that closing would leave unanswered. */
export function CloseConfirmDetailView({ item }: { item: CommandViewItem }) {
	const { viewModel } = useCloseConfirmDetail(item);
	return (
		<section
			aria-label={translate("threadLifecycle.detail.label")}
			className="flex flex-col gap-3 p-4"
		>
			<h2 className="font-semibold text-sm">{viewModel.message}</h2>
			<ul className="flex list-disc flex-col gap-1 pl-4 text-sm">
				{viewModel.questions.map((question) => (
					<li key={question}>{question}</li>
				))}
			</ul>
		</section>
	);
}
