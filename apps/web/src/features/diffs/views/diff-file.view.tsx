import { CommentedHunkView } from "@/features/anchored-comments";
import { cx } from "@/shared/lib/cx";
import { Icon } from "@/shared/ui/icon";
import { LazyRegion } from "@/shared/ui/lazy-region";
import { ScrollArea } from "@/shared/ui/scroll-area";
import { ScrollIntoViewWhen } from "@/shared/ui/scroll-into-view";
import type { DiffFileViewModel, DiffViewHandlers, DiffViewModel } from "../types/diff.types";

type FileHandlers = Omit<DiffViewHandlers, "onToggleMode" | "onOpenPicker" | "onCompare">;

/**
 * One file of the stream: a header that sticks while its rows scroll (path, status, counts, the viewed mark), then its
 * hunks (drawn when they are near, each scrolling sideways inside the block), a note for a file collapsed by rule, or
 * nothing for a viewed file (folded).
 */
export function DiffFileView({
	file,
	comments,
	commentable,
	handlers,
}: {
	file: DiffFileViewModel;
	comments: DiffViewModel["comments"];
	/** False on a comparison (#849): its lines are no version's, so nothing is picked to comment on. */
	commentable: boolean;
	handlers: FileHandlers;
}) {
	return (
		<ScrollIntoViewWhen
			active={file.scrollTo}
			data-diff-file={file.path}
			data-current={file.current ? "true" : undefined}
			className="rounded-panel border border-line bg-surface"
		>
			<section aria-label={file.path} className="overflow-clip rounded-panel">
				<header
					className={cx(
						"sticky top-0 z-10 flex min-h-8 items-center gap-2 bg-panel px-3 py-1 font-mono text-xs max-md:min-h-11",
						(file.viewed || file.note || file.hunks.length > 0) && "border-line border-b",
						file.current && "shadow-[inset_2px_0_var(--color-accent)]",
					)}
				>
					<span role="img" aria-label={file.status.label} className="w-3 text-ink-muted">
						{file.status.letter}
					</span>
					<h3 className="min-w-0 truncate font-semibold text-ink" title={file.path}>
						{file.path}
					</h3>
					{file.renamedFrom && <span className="truncate text-ink-muted">{file.renamedFrom}</span>}
					<span className="ml-auto flex shrink-0 items-center gap-2">
						<span className="text-diff-added-ink">{file.additions}</span>
						<span className="text-diff-removed-ink">{file.deletions}</span>
						<button
							type="button"
							aria-pressed={file.viewed}
							aria-label={file.viewedLabel}
							title={file.viewedLabel}
							onClick={() => handlers.onToggleViewed(file.path)}
							className={cx(
								"flex size-6 items-center justify-center rounded-control border focus-visible:outline-2 focus-visible:outline-focus max-md:size-9",
								file.viewed
									? "border-accent bg-accent-soft text-accent-strong"
									: "border-line text-transparent hover:text-ink-muted",
							)}
						>
							<Icon name="check" className="size-3.5" />
						</button>
					</span>
				</header>
				{file.note ? (
					<p
						className={cx(
							"flex flex-wrap items-center gap-x-3 px-3 py-2 text-xs",
							file.note.tone === "warning" ? "text-warning" : "text-ink-muted",
						)}
					>
						<span data-diff-note={file.note.tone}>{file.note.text}</span>
						{file.note.link && (
							<a
								href={file.note.link.href}
								target="_blank"
								rel="noopener noreferrer"
								className="inline-flex items-center gap-1 rounded-control font-medium text-accent-strong hover:underline focus-visible:outline-2 focus-visible:outline-focus max-md:min-h-11"
							>
								{file.note.link.label}
								<Icon name="link" className="size-3" />
							</a>
						)}
					</p>
				) : (
					file.hunks.length > 0 && (
						<LazyRegion height={file.height} eager={file.eager}>
							<ScrollArea axis="x" surface="surface" viewportClassName="@container">
								<div className="w-max min-w-full">
									{file.hunks.map((hunk) => (
										<CommentedHunkView
											key={hunk.key}
											hunk={hunk}
											language={file.language}
											path={file.path}
											comments={comments}
											handlers={commentable ? handlers : null}
										/>
									))}
								</div>
							</ScrollArea>
						</LazyRegion>
					)
				)}
			</section>
		</ScrollIntoViewWhen>
	);
}
