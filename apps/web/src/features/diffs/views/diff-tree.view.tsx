import { translate } from "@/core/i18n/translate";
import type { DiffTreeRowViewModel } from "@/features/diff-code";
import { cx } from "@/shared/lib/cx";
import { CommandLink } from "@/shared/ui/command-link";
import { Icon } from "@/shared/ui/icon";
import { ScrollArea } from "@/shared/ui/scroll-area";
import type { DiffViewModel } from "../types/diff.types";

function TreeRows({ rows }: { rows: readonly DiffTreeRowViewModel[] }) {
	return (
		<ul className="flex flex-col gap-px">
			{rows.map((row) =>
				row.kind === "dir" ? (
					<li key={row.key} className="truncate px-2 pt-2 pb-0.5 text-ink-muted text-xs">
						{row.name}
					</li>
				) : (
					<li key={row.key}>
						<CommandLink
							href={row.href}
							exact
							current={row.current}
							title={`${row.status.label} · ${row.name}`}
							className={cx(
								"flex min-h-7 items-center gap-1.5 rounded-control px-2 text-xs hover:bg-hover focus-visible:outline-2 focus-visible:outline-focus",
								row.depth > 0 && "pl-3",
								row.current && "bg-selected font-medium shadow-[inset_2px_0_var(--color-accent)]",
							)}
						>
							<span aria-hidden="true" className="w-3 font-mono text-ink-muted">
								{row.status.letter}
							</span>
							<span className="min-w-0 flex-1 truncate">{row.name}</span>
							{row.viewed && (
								<span
									role="img"
									aria-label={translate("diffs.viewed.badge")}
									className="text-accent-strong"
								>
									<Icon name="check" className="size-3" />
								</span>
							)}
							<span className="font-mono text-diff-added-ink">{row.additions}</span>
							<span className="font-mono text-diff-removed-ink">{row.deletions}</span>
						</CommandLink>
					</li>
				),
			)}
		</ul>
	);
}

/** The file tree of the full width view: folders, status letters, counts and viewed ticks; collapsed files after the rest. */
export function DiffTreeView({ viewModel }: { viewModel: DiffViewModel }) {
	return (
		<nav
			aria-label={translate("diffs.tree.label")}
			className="flex min-h-0 w-64 shrink-0 flex-col border-line border-r bg-panel"
		>
			<ScrollArea surface="panel" className="flex-1" viewportClassName="flex flex-col gap-3 p-2">
				<section>
					<h2 className="px-2 pb-1 font-medium text-ink-muted text-xs uppercase tracking-wide">
						{viewModel.treeTitle}
					</h2>
					<TreeRows rows={viewModel.tree} />
				</section>
				{viewModel.collapsedTree.length > 0 && (
					<section>
						<h2 className="px-2 pb-1 font-medium text-ink-muted text-xs uppercase tracking-wide">
							{viewModel.collapsedTitle}
						</h2>
						<TreeRows rows={viewModel.collapsedTree} />
					</section>
				)}
			</ScrollArea>
		</nav>
	);
}

/** In the panel (and on a phone) the tree folds into a row of file chips above the stream. */
export function DiffSwitcherView({ viewModel }: { viewModel: DiffViewModel }) {
	return (
		<nav aria-label={translate("diffs.switcher.label")} className="border-line border-b">
			<ScrollArea axis="x" surface="surface" viewportClassName="flex gap-1.5 px-3 py-2">
				{viewModel.switcher.map((item) => (
					<CommandLink
						key={item.key}
						href={item.href}
						exact
						current={item.current}
						className={cx(
							"inline-flex min-h-7 shrink-0 items-center rounded-control border px-2 font-mono text-xs focus-visible:outline-2 focus-visible:outline-focus max-md:min-h-11",
							item.current
								? "border-accent bg-accent-soft font-medium text-accent-strong"
								: "border-line bg-surface text-ink hover:bg-hover",
						)}
					>
						{item.label}
					</CommandLink>
				))}
			</ScrollArea>
		</nav>
	);
}
