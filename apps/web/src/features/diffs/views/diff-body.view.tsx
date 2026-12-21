import { translate } from "@/core/i18n/translate";
import { DiffBannerView } from "@/features/diff-code";
import { DiffComparisonNoticeView, DiffComparisonPickerView } from "@/features/diff-comparisons";
import { cx } from "@/shared/lib/cx";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { Icon } from "@/shared/ui/icon";
import type { DiffSurface, DiffViewHandlers, DiffViewModel } from "../types/diff.types";
import { DiffStreamView } from "./diff-stream.view";
import { DiffSwitcherView, DiffTreeView } from "./diff-tree.view";

const link =
	"inline-flex min-h-7 items-center gap-1.5 rounded-control px-2 text-ink-muted text-xs hover:bg-hover hover:text-ink focus-visible:outline-2 focus-visible:outline-focus max-md:min-h-11";

const modes = ["unified", "split"] as const;

/** Unified or split: two buttons, the chosen one pressed. */
function ModeToggle({
	viewModel,
	handlers,
}: {
	viewModel: DiffViewModel;
	handlers: Pick<DiffViewHandlers, "onToggleMode">;
}) {
	return (
		// biome-ignore lint/a11y/useSemanticElements: a group of toggle buttons, not a form fieldset
		<div
			role="group"
			aria-label={translate("diffs.mode.label")}
			className="flex rounded-control border border-line"
		>
			{modes.map((mode) => {
				const pressed = viewModel.mode === mode;
				return (
					<button
						key={mode}
						type="button"
						aria-pressed={pressed}
						onClick={pressed ? undefined : handlers.onToggleMode}
						className={cx(
							"min-h-7 px-2.5 text-xs first:rounded-l-control last:rounded-r-control focus-visible:outline-2 focus-visible:outline-focus",
							pressed ? "bg-selected font-medium text-ink" : "text-ink-muted hover:bg-hover",
						)}
					>
						{translate(mode === "unified" ? "diffs.mode.unified" : "diffs.mode.split")}
					</button>
				);
			})}
		</div>
	);
}

function Versions({
	viewModel,
	handlers,
}: {
	viewModel: DiffViewModel;
	handlers: Pick<DiffViewHandlers, "onOpenPicker" | "onCompare">;
}) {
	const picker = viewModel.comparison.picker && (
		<DiffComparisonPickerView picker={viewModel.comparison.picker} handlers={handlers} />
	);
	if (viewModel.versions.length === 0) {
		return <Badge>{viewModel.versionLabel}</Badge>;
	}
	return (
		<nav aria-label={translate("diffs.versions")} className="flex items-center gap-1">
			<Badge tone="accent">{viewModel.versionLabel}</Badge>
			{viewModel.versions.map((version) => (
				<CommandLink
					key={version.id}
					href={version.href}
					exact
					current={version.current}
					className={cx(
						"rounded-control px-1.5 text-xs focus-visible:outline-2 focus-visible:outline-focus",
						version.current ? "font-medium text-ink" : "text-accent-strong hover:underline",
					)}
				>
					{version.label}
				</CommandLink>
			))}
			{picker}
		</nav>
	);
}

/** The full width view's bar: back to the thread, what the diff is, its versions, the mode and how much is viewed. */
function PageHeader({
	viewModel,
	handlers,
}: {
	viewModel: DiffViewModel;
	handlers: Pick<DiffViewHandlers, "onToggleMode" | "onOpenPicker" | "onCompare">;
}) {
	return (
		<header className="flex flex-wrap items-center gap-x-3 gap-y-1 border-line border-b px-3 py-2">
			{viewModel.threadHref && (
				<CommandLink href={viewModel.threadHref} className={link}>
					<Icon name="back" className="size-3.5" />
					{translate("diffs.back")}
				</CommandLink>
			)}
			<h1 className="min-w-0 truncate font-semibold">{viewModel.title}</h1>
			<span className="text-ink-muted text-xs">{viewModel.repo}</span>
			<Badge>{viewModel.source}</Badge>
			<span className="text-ink-muted text-xs max-md:hidden" data-diff-author>
				{viewModel.author}
			</span>
			<Versions viewModel={viewModel} handlers={handlers} />
			<span className="text-ink-muted text-xs max-md:hidden">{viewModel.range}</span>
			<span className="ml-auto flex items-center gap-3">
				{viewModel.canSplit && <ModeToggle viewModel={viewModel} handlers={handlers} />}
				<span className="text-ink-muted text-xs" data-diff-viewed>
					{viewModel.viewedLabel}
				</span>
			</span>
			{viewModel.modeNote && <p className="w-full text-ink-muted text-xs">{viewModel.modeNote}</p>}
		</header>
	);
}

/** The panel's header: "Diff · worktree · v1", full width and close; then the counts and the mode. */
function PanelHeader({
	viewModel,
	handlers,
}: {
	viewModel: DiffViewModel;
	handlers: Pick<DiffViewHandlers, "onOpenPicker" | "onCompare">;
}) {
	return (
		<header className="flex flex-col gap-1 border-line border-b px-3 py-2">
			<div className="flex flex-wrap items-center gap-2">
				<h2 className="font-semibold">{translate("diffs.panel.title")}</h2>
				<Badge>{viewModel.source}</Badge>
				<Versions viewModel={viewModel} handlers={handlers} />
				<span className="ml-auto flex items-center gap-1">
					{viewModel.fullWidthHref && (
						<CommandLink href={viewModel.fullWidthHref} className={link}>
							{translate("diffs.fullWidth")}
							<Icon name="expand" className="size-3.5" />
						</CommandLink>
					)}
					{viewModel.closeHref && (
						<CommandLink
							href={viewModel.closeHref}
							aria-label={translate("diffs.panel.close")}
							className={link}
						>
							<Icon name="close" className="size-3.5" />
						</CommandLink>
					)}
				</span>
			</div>
			<p className="truncate font-medium text-sm" title={viewModel.title}>
				{viewModel.title}
			</p>
			<p className="flex flex-wrap items-center gap-x-3 text-ink-muted text-xs">
				<span>{viewModel.repo}</span>
				<span data-diff-author>{viewModel.author}</span>
				<span>{viewModel.stats}</span>
				<span>{translate("diffs.mode.unified")}</span>
				<span className="truncate" title={viewModel.range}>
					{viewModel.range}
				</span>
			</p>
			{viewModel.modeNote && <p className="text-ink-muted text-xs">{viewModel.modeNote}</p>}
		</header>
	);
}

/**
 * The diff view's content, pure over its view model: the page (full width: a bar, the file tree on the left, every file
 * in one scroll) or the panel (a header, the tree folded into a file switcher, the stream). The workshop draws it with samples.
 */
export function DiffBodyView({
	viewModel,
	handlers,
	surface,
}: {
	viewModel: DiffViewModel;
	handlers: DiffViewHandlers;
	surface: DiffSurface;
}) {
	if (viewModel.state === "loading") {
		return <p className="p-4 text-ink-muted">{translate("diffs.loading")}</p>;
	}
	if (viewModel.state === "failed") {
		return (
			<p role="alert" className="p-4 text-danger">
				{viewModel.failure}
			</p>
		);
	}
	return (
		<div data-diff-surface={surface} className="flex min-h-0 flex-1 flex-col">
			{surface === "page" ? (
				<PageHeader viewModel={viewModel} handlers={handlers} />
			) : (
				<PanelHeader viewModel={viewModel} handlers={handlers} />
			)}
			<DiffComparisonNoticeView comparison={viewModel.comparison} handlers={handlers} />
			{viewModel.newer && <DiffBannerView banner={viewModel.newer} name="newer" />}
			{viewModel.omitted && <DiffBannerView banner={viewModel.omitted} name="omitted" />}
			{(surface === "panel" || viewModel.narrow) && <DiffSwitcherView viewModel={viewModel} />}
			<div className="flex min-h-0 flex-1">
				{surface === "page" && !viewModel.narrow && <DiffTreeView viewModel={viewModel} />}
				<DiffStreamView viewModel={viewModel} handlers={handlers} />
			</div>
		</div>
	);
}
