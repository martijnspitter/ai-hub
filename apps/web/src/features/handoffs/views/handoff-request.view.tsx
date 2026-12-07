import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { Dialog } from "@/shared/ui/dialog";
import { fieldClass } from "@/shared/ui/field-styles";
import { Input } from "@/shared/ui/input";
import { Textarea } from "@/shared/ui/textarea";
import { useHandoffRequest } from "../use-cases/use-handoff-request.use-case";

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
					<label htmlFor="handoff-what" className="flex flex-col gap-1 text-sm">
						<span className="font-medium">{translate("handoffs.what")}</span>
						<Textarea
							id="handoff-what"
							className={fieldClass}
							name="what"
							rows={4}
							maxLength={viewModel.maxWhat}
							value={viewModel.form.what}
							onChange={handlers.onWhatChange}
						/>
					</label>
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
