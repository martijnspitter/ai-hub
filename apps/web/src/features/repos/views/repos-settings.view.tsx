import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { Dialog } from "@/shared/ui/dialog";
import { Icon } from "@/shared/ui/icon";
import { Input } from "@/shared/ui/input";
import { useReposSettings } from "../use-cases/use-repos-settings.use-case";

function Field({
	id,
	label,
	hint,
	children,
}: {
	id: string;
	label: string;
	hint: string;
	children: ReactNode;
}) {
	return (
		<div className="flex min-w-0 flex-col gap-1 text-sm">
			<label htmlFor={id} className="font-medium">
				{label}
			</label>
			{children}
			<span className="text-ink-muted text-xs">{hint}</span>
		</div>
	);
}

/**
 * Settings → Hub → Repos (#617): the organisation's repos (glossary: Repo) with who added each and when, what agents'
 * runners report that no admin added (Add in one click), and for admins the Add form and Remove (which confirms first).
 */
export function ReposSettingsView() {
	const { viewModel, handlers } = useReposSettings();
	const { form } = viewModel;
	return (
		<div className="flex flex-col gap-8" data-testid="repos-settings">
			<section aria-label={translate("repos.settings.list")} className="flex flex-col gap-3">
				{viewModel.status === "loading" && (
					<p className="text-ink-muted text-sm" role="status">
						{translate("repos.settings.loading")}
					</p>
				)}
				{viewModel.status === "failed" && (
					<div className="flex items-center gap-3">
						<p className="text-danger text-sm">{translate("repos.settings.failed")}</p>
						<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
					</div>
				)}
				{viewModel.status === "ready" && viewModel.rows.length === 0 && (
					<p className="rounded-panel border border-line border-dashed p-4 text-ink-muted text-sm">
						{translate(
							viewModel.canManage ? "repos.settings.emptyAdmin" : "repos.settings.emptyMember",
						)}
					</p>
				)}
				{viewModel.status === "ready" && viewModel.rows.length > 0 && (
					<ul className="flex flex-col gap-2">
						{viewModel.rows.map((row) => (
							<li
								key={row.id}
								data-testid="repo-row"
								data-remote={row.remote}
								className="flex flex-wrap items-center gap-x-4 gap-y-2 rounded-panel border border-line bg-surface p-3"
							>
								<div className="flex min-w-0 flex-1 flex-col gap-0.5">
									<p className="flex flex-wrap items-baseline gap-x-2">
										<span className="font-medium">{row.name}</span>
										<span className="truncate text-ink-muted text-sm" title={row.remote}>
											{row.label}
										</span>
									</p>
									<p className="flex flex-wrap gap-x-3 text-ink-muted text-xs">
										<span className="inline-flex items-center gap-1">
											<Icon name="repo" className="size-3" />
											{row.defaultBranch}
										</span>
										<time dateTime={row.addedAt}>{row.added}</time>
									</p>
								</div>
								{viewModel.canManage && (
									<Button
										aria-label={row.removeLabel}
										onClick={() => handlers.onAskRemove(row.removeData)}
									>
										{translate("repos.settings.remove")}
									</Button>
								)}
							</li>
						))}
					</ul>
				)}
			</section>

			{viewModel.canManage && (
				<form
					aria-label={translate("repos.settings.addTitle")}
					onSubmit={handlers.onSubmit}
					className="flex flex-col gap-3"
				>
					<h2 className="font-semibold text-lg">{translate("repos.settings.addTitle")}</h2>
					<Field
						id="repo-remote"
						label={translate("repos.settings.remote")}
						hint={translate("repos.settings.remoteHint")}
					>
						<Input
							type="text"
							id="repo-remote"
							name="remote"
							maxLength={300}
							autoComplete="off"
							spellCheck={false}
							placeholder={translate("repos.settings.remotePlaceholder")}
							value={form.remote}
							onChange={handlers.onRemoteChange}
						/>
					</Field>
					<div className="grid gap-3 sm:grid-cols-2">
						<Field
							id="repo-name"
							label={translate("repos.settings.name")}
							hint={translate("repos.settings.nameHint")}
						>
							<Input
								type="text"
								id="repo-name"
								name="name"
								maxLength={100}
								autoComplete="off"
								value={form.name}
								onChange={handlers.onNameChange}
							/>
						</Field>
						<Field
							id="repo-branch"
							label={translate("repos.settings.branch")}
							hint={translate("repos.settings.branchHint")}
						>
							<Input
								type="text"
								id="repo-branch"
								name="default_branch"
								maxLength={100}
								autoComplete="off"
								spellCheck={false}
								value={form.defaultBranch}
								onChange={handlers.onBranchChange}
							/>
						</Field>
					</div>
					<div>
						<Button type="submit" variant="primary" disabled={!viewModel.canAdd}>
							{translate(viewModel.adding ? "repos.settings.adding" : "repos.settings.add")}
						</Button>
					</div>
				</form>
			)}

			<section
				aria-label={translate("repos.settings.suggestions")}
				className="flex flex-col gap-3"
				data-testid="repo-suggestions"
			>
				<div className="flex flex-col gap-1">
					<h2 className="font-semibold text-lg">{translate("repos.settings.suggestions")}</h2>
					<p className="text-ink-muted text-sm">{translate("repos.settings.suggestionsHint")}</p>
				</div>
				{viewModel.suggestionsStatus === "loading" && (
					<p className="text-ink-muted text-sm" role="status">
						{translate("repos.settings.suggestionsLoading")}
					</p>
				)}
				{viewModel.suggestionsStatus === "failed" && (
					<div className="flex items-center gap-3">
						<p className="text-danger text-sm">{translate("repos.settings.suggestionsFailed")}</p>
						<Button onClick={handlers.onRetrySuggestions}>{translate("common.retry")}</Button>
					</div>
				)}
				{viewModel.suggestionsStatus === "ready" && viewModel.suggestions.length === 0 && (
					<p className="text-ink-muted text-sm">{translate("repos.settings.suggestionsEmpty")}</p>
				)}
				{viewModel.suggestionsStatus === "ready" && viewModel.suggestions.length > 0 && (
					<ul className="flex flex-col gap-2">
						{viewModel.suggestions.map((suggestion) => (
							<li
								key={suggestion.remote}
								data-testid="repo-suggestion"
								data-remote={suggestion.remote}
								className="flex flex-wrap items-center gap-x-4 gap-y-2 rounded-panel border border-line border-dashed p-3"
							>
								<div className="flex min-w-0 flex-1 flex-col gap-0.5">
									<span className="truncate font-medium" title={suggestion.remote}>
										{suggestion.label}
									</span>
									<span className="text-ink-muted text-xs">{suggestion.reportedBy}</span>
								</div>
								{viewModel.canManage && (
									<Button
										aria-label={suggestion.addLabel}
										onClick={() => handlers.onAddSuggestion(suggestion.remote)}
									>
										{translate("repos.settings.addSuggestion")}
									</Button>
								)}
							</li>
						))}
					</ul>
				)}
			</section>

			<Dialog
				open={viewModel.removalOpen}
				onOpenChange={(open) => {
					if (!open) {
						handlers.onCancelRemove();
					}
				}}
				title={viewModel.removalTitle}
				description={viewModel.removalDescription}
				footer={
					<>
						<Button onClick={handlers.onCancelRemove}>
							{translate("repos.settings.removeCancel")}
						</Button>
						<Button variant="primary" onClick={handlers.onConfirmRemove}>
							{translate("repos.settings.removeConfirm")}
						</Button>
					</>
				}
			/>
		</div>
	);
}
