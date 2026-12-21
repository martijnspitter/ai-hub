import { markdownEditorLabels } from "@/core/i18n/markdown-editor-labels";
import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { Dialog } from "@/shared/ui/dialog";
import { Input } from "@/shared/ui/input";
import { MarkdownEditor } from "@/shared/ui/markdown-editor";
import { useHandoffRequest } from "../use-cases/use-handoff-request.use-case";

const noSubmit = () => undefined;

/**
 * The "Hand off" action of a thread (glossary: Handoff, #187, #449): the button opens the command centre to pick the
 * agent; the form here is the dialog that follows, with the agent as fixed text, to say what to do. Its owner accepts;
 * the thread shows where it stands as a card.
 */
export function HandoffRequestView({ threadId }: { threadId: string }) {
	const { viewModel, handlers } = useHandoffRequest(threadId);
	return (
		<div className="relative shrink-0">
			<Button variant="ghost" title={translate("handoffs.hint")} onClick={handlers.onOpen}>
				{translate("handoffs.action")}
			</Button>
			<Dialog
				open={viewModel.open}
				onOpenChange={(open) => {
					if (!open) {
						handlers.onClose();
					}
				}}
				title={translate("handoffs.form")}
				description={translate("handoffs.intro")}
			>
				<form
					aria-label={translate("handoffs.form")}
					onSubmit={handlers.onSubmit}
					className="flex flex-col gap-3"
				>
					<div className="flex flex-col gap-1 text-sm">
						<span className="font-medium">{translate("handoffs.agent")}</span>
						<p data-testid="handoff-agent">{viewModel.agent}</p>
					</div>
					<div className="flex flex-col gap-1 text-sm">
						<span id="handoff-what-label" className="font-medium">
							{translate("handoffs.what")}
						</span>
						{/* `↵` is a line and `⌘↵` does nothing, as in the textarea before: the button sends. */}
						<MarkdownEditor
							value={viewModel.form.what}
							onChange={handlers.onWhatChange}
							onSubmit={noSubmit}
							enter="newline"
							label={translate("handoffs.what")}
							labels={markdownEditorLabels()}
							toolbar
							autoFocus
							minLines={4}
							maxLength={viewModel.maxWhat}
							aria={{ "aria-labelledby": "handoff-what-label" }}
						/>
					</div>
					<label className="flex flex-col gap-1 text-sm">
						<span className="font-medium">{translate("handoffs.repo")}</span>
						<Input
							type="text"
							name="repo"
							maxLength={viewModel.maxRepo}
							placeholder={translate("handoffs.repoPlaceholder")}
							value={viewModel.form.repo}
							onChange={handlers.onRepoChange}
						/>
					</label>
					{viewModel.failed && (
						<p role="alert" className="text-danger text-sm">
							{translate("handoffs.failed")}
						</p>
					)}
					<div className="flex justify-end gap-2">
						<Button onClick={handlers.onClose}>{translate("common.cancel")}</Button>
						<Button type="submit" variant="primary" disabled={!viewModel.canSubmit}>
							{viewModel.sending ? translate("handoffs.sending") : translate("handoffs.send")}
						</Button>
					</div>
				</form>
			</Dialog>
		</div>
	);
}
