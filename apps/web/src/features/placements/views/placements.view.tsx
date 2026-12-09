import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { Input } from "@/shared/ui/input";
import type { PlacementRowViewModel } from "../types/placements.types";
import { usePlacements } from "../use-cases/use-placements.use-case";

const checkClasses = {
	success: "text-sm text-success",
	danger: "text-danger text-sm",
	warning: "text-sm text-warning",
	accent: "text-ink-muted text-sm",
	neutral: "text-ink-muted text-sm",
} as const;

type Handlers = ReturnType<typeof usePlacements>["handlers"];

function PlacementRow({
	row,
	runnerName,
	saving,
	handlers,
}: {
	row: PlacementRowViewModel;
	runnerName: string;
	saving: boolean;
	handlers: Handlers;
}) {
	const name = `placement-${row.key}`;
	const fieldId = `${name}-folder`;
	return (
		<li
			data-testid="placement-row"
			data-remote={row.remote}
			className="flex flex-col gap-2 rounded-panel border border-line bg-surface p-3"
		>
			<div className="flex flex-wrap items-center gap-x-3 gap-y-1">
				<span className="min-w-0 truncate font-medium" title={row.remote}>
					{row.label}
				</span>
				<Badge tone={row.checkout.tone}>{row.checkout.text}</Badge>
			</div>
			{row.readOnly ? (
				<p className="text-ink-muted text-sm" data-testid="placement-environment">
					{row.check?.text}
				</p>
			) : (
				<form
					className="flex flex-col gap-2"
					onSubmit={(event) => {
						event.preventDefault();
						if (row.canSave && !saving) {
							handlers.onSave(row.saveData);
						}
					}}
				>
					<div
						role="radiogroup"
						aria-label={translate("placements.choice", { repo: row.label })}
						className="flex flex-wrap gap-x-5 gap-y-1"
					>
						<label className="flex min-h-11 items-center gap-2 text-sm">
							<input
								type="radio"
								name={name}
								className="size-4 accent-accent"
								checked={row.mode === "automatic"}
								onChange={() =>
									handlers.onChooseAutomatic(row.runnerId, row.repoId, row.key, row.savedFolder)
								}
							/>
							<span className="flex flex-col">
								<span>{translate("placements.mode.automatic")}</span>
								<span className="text-ink-muted text-xs">
									{translate("placements.mode.automaticHint")}
								</span>
							</span>
						</label>
						<label className="flex min-h-11 items-center gap-2 text-sm">
							<input
								type="radio"
								name={name}
								className="size-4 accent-accent"
								checked={row.mode === "folder"}
								onChange={() => handlers.onChooseFolder(row.key, row.folder)}
							/>
							<span>{translate("placements.mode.folder")}</span>
						</label>
					</div>
					{row.mode === "folder" && (
						<div className="flex flex-col gap-1">
							<label htmlFor={fieldId} className="sr-only">
								{translate("placements.folder.label", { repo: row.label, name: runnerName })}
							</label>
							<div className="flex flex-wrap items-center gap-2">
								<Input
									id={fieldId}
									type="text"
									className="min-w-0 flex-1"
									maxLength={4096}
									autoComplete="off"
									spellCheck={false}
									placeholder={translate("placements.folder.placeholder")}
									value={row.folder}
									onChange={(event) => handlers.onFolderChange(row.key, event)}
								/>
								<Button type="submit" variant="primary" disabled={!row.canSave || saving}>
									{translate(saving ? "placements.saving" : "placements.save")}
								</Button>
							</div>
							<span className="text-ink-muted text-xs">{translate("placements.folder.hint")}</span>
						</div>
					)}
					{row.check && (
						<p
							role="status"
							data-testid="placement-check"
							data-check={row.check.state}
							className={checkClasses[row.check.tone]}
						>
							{row.check.text}
						</p>
					)}
				</form>
			)}
		</li>
	);
}

/**
 * Settings → My agent → "Where your agent works" (#618): per runner of yours and per org repo, Automatic or a folder,
 * the daemon's check of that folder (live), whether the repo is checked out and what the daemon's clones weigh.
 * Only you see this: the hub sends the folders to your person token only.
 */
export function PlacementsView() {
	const { viewModel, handlers } = usePlacements();
	return (
		<section
			aria-labelledby="placements-title"
			className="flex flex-col gap-4"
			data-testid="placements"
		>
			<div className="flex flex-col gap-1">
				<h2 id="placements-title" className="font-semibold text-lg">
					{translate("placements.title")}
				</h2>
				<p className="text-ink-muted text-sm">{translate("placements.description")}</p>
			</div>
			{viewModel.status === "loading" && (
				<p className="text-ink-muted text-sm" role="status">
					{translate("placements.loading")}
				</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger text-sm">{translate("placements.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{viewModel.empty === "runners" && (
				<div className="flex flex-col gap-1 rounded-panel border border-line border-dashed p-4 text-sm">
					<p>{translate("placements.emptyRunners.title")}</p>
					<p className="text-ink-muted">{translate("placements.emptyRunners.hint")}</p>
				</div>
			)}
			{viewModel.noRepos && (
				<div className="flex flex-col gap-1 rounded-panel border border-line border-dashed p-4 text-sm">
					<p className="text-ink-muted">{translate("placements.emptyRepos.text")}</p>
					<CommandLink
						href={paths.settings("repos")}
						className="self-start text-accent-strong hover:underline"
					>
						{translate("placements.emptyRepos.link")}
					</CommandLink>
				</div>
			)}
			{viewModel.sections.map((runner) => (
				<div
					key={runner.id}
					data-testid="placement-runner"
					data-runner={runner.id}
					className="flex flex-col gap-2"
				>
					<div className="flex flex-wrap items-center gap-x-3 gap-y-1">
						<h3 className="font-medium">{runner.name}</h3>
						<Badge tone={runner.tone}>{runner.presence}</Badge>
						<span className="text-ink-muted text-xs" data-testid="placement-disk">
							{runner.disk}
						</span>
					</div>
					{runner.placementsStatus === "loading" && (
						<p className="text-ink-muted text-sm" role="status">
							{translate("placements.runnerLoading")}
						</p>
					)}
					{runner.placementsStatus === "failed" && (
						<div className="flex items-center gap-3">
							<p className="text-danger text-sm">{translate("placements.runnerFailed")}</p>
							<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
						</div>
					)}
					{runner.placementsStatus === "ready" && (
						<ul
							aria-label={translate("placements.runnerRepos", { name: runner.name })}
							className="flex flex-col gap-2"
						>
							{runner.rows.map((row) => (
								<PlacementRow
									key={row.key}
									row={row}
									runnerName={runner.name}
									saving={viewModel.saving}
									handlers={handlers}
								/>
							))}
						</ul>
					)}
				</div>
			))}
		</section>
	);
}
