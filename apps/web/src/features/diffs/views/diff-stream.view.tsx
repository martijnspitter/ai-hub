import { translate } from "@/core/i18n/translate";
import { OutdatedCommentsView } from "@/features/anchored-comments";
import { ScrollArea } from "@/shared/ui/scroll-area";
import type { DiffFileViewModel, DiffViewHandlers, DiffViewModel } from "../types/diff.types";
import { DiffFileView } from "./diff-file.view";

/**
 * Every file in one scroll (layout A, "Tree and stream"): the files one under the other with sticky headers, then the
 * files collapsed by rule as notes under "Collapsed". Rows are drawn only near the viewport (`LazyRegion`).
 */
export function DiffStreamView({
	viewModel,
	handlers,
}: {
	viewModel: DiffViewModel;
	handlers: Omit<DiffViewHandlers, "onToggleMode" | "onOpenPicker" | "onCompare">;
}) {
	const drawn = (file: DiffFileViewModel) => (
		<DiffFileView
			key={file.key}
			file={file}
			comments={viewModel.comments}
			commentable={viewModel.commentable}
			handlers={handlers}
		/>
	);
	return (
		<ScrollArea
			surface="panel"
			label={translate("diffs.stream")}
			className="min-w-0 flex-1"
			// No padding on the scroller: a sticky header sticks to its edge, so rows can't show above it. The gap is inside.
			viewportClassName="flex flex-col"
		>
			<div className="flex flex-col gap-3 p-3 max-md:p-2">
				{viewModel.files.map(drawn)}
				<OutdatedCommentsView comments={viewModel.comments} />
				{viewModel.collapsedFiles.length > 0 && (
					<section aria-label={viewModel.collapsedTitle} className="flex flex-col gap-3">
						<h2 className="px-1 font-medium text-ink-muted text-xs uppercase tracking-wide">
							{viewModel.collapsedTitle}
						</h2>
						{viewModel.collapsedFiles.map(drawn)}
					</section>
				)}
			</div>
		</ScrollArea>
	);
}
