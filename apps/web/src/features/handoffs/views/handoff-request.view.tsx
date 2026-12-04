import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { Textarea } from "@/shared/ui/textarea";
import { useHandoffRequest } from "../use-cases/use-handoff-request.use-case";

const fieldClass =
	"rounded-control border border-line bg-surface px-3 py-1.5 text-sm focus-visible:outline-2 focus-visible:outline-focus";

/**
 * The "Hand off" action of a thread (glossary: Handoff, #187): opens a form to ask another person's agent to take on
 * work. Its owner accepts; the thread shows where it stands as a card.
 */
export function HandoffRequestView({ threadId }: { threadId: string }) {
	const { viewModel, handlers } = useHandoffRequest(threadId);
	return (
		<div className="relative shrink-0">
			<Button
				variant="ghost"
				aria-expanded={viewModel.open}
				aria-haspopup="dialog"
				title={translate("handoffs.hint")}
				onClick={viewModel.open ? handlers.onClose : handlers.onOpen}
			>
				{translate("handoffs.action")}
			</Button>
			{viewModel.open && (
				<form
					aria-label={translate("handoffs.form")}
					onSubmit={handlers.onSubmit}
					className="absolute top-full right-0 z-10 mt-1 flex w-96 max-w-[90vw] flex-col gap-3 rounded-panel border border-line bg-surface p-4 shadow-overlay"
				>
					<p className="text-ink-muted text-sm">{translate("handoffs.intro")}</p>
					{viewModel.agentsStatus === "loading" && (
						<p className="text-ink-muted text-sm">{translate("handoffs.loading")}</p>
					)}
					{viewModel.agentsStatus === "failed" && (
						<div className="flex items-center gap-3">
							<p className="text-danger text-sm">{translate("handoffs.loadFailed")}</p>
							<Button onClick={handlers.onRetryAgents}>{translate("common.retry")}</Button>
						</div>
					)}
					<label className="flex flex-col gap-1 text-sm">
						<span className="font-medium">{translate("handoffs.agent")}</span>
						<select
							className={fieldClass}
							name="agent"
							value={viewModel.form.agent}
							onChange={handlers.onAgentChange}
						>
							<option value="">{translate("handoffs.agentPlaceholder")}</option>
							{viewModel.options.map((option) => (
								<option key={option.handle} value={option.handle}>
									{option.label}
								</option>
							))}
						</select>
					</label>
					{viewModel.picked && (
						<div className="flex flex-col gap-0.5 text-ink-muted text-xs">
							<p>{viewModel.picked.owner}</p>
							{viewModel.picked.description && <p>{viewModel.picked.description}</p>}
							{viewModel.picked.tags && (
								<p>{translate("handoffs.tags", { tags: viewModel.picked.tags })}</p>
							)}
							{viewModel.picked.repos && (
								<p>{translate("handoffs.repos", { repos: viewModel.picked.repos })}</p>
							)}
						</div>
					)}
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
						<input
							className={fieldClass}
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
			)}
		</div>
	);
}
