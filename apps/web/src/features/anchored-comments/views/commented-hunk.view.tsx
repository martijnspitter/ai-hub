import {
	type DiffHunkBelow,
	DiffHunkView,
	type DiffHunkViewModel,
	type DiffLineRef,
} from "@/features/diff-code";
import type { DiffCommentHandlers, DiffCommentsViewModel } from "../types/anchored-comments.types";
import { hunkKey, lineKey } from "../types/place-keys";
import { PlaceCommentsView } from "./inline-comments.view";

/** What a hunk of `path` draws under its rows and its `@@` line: the threads on them and the box being written. */
function belowOf(
	path: string,
	comments: DiffCommentsViewModel,
	handlers: DiffCommentHandlers,
): DiffHunkBelow {
	return {
		row: (refs: readonly DiffLineRef[]) => {
			const places = refs.flatMap((ref) => comments.at[lineKey(path, ref.side, ref.line)] ?? []);
			return places.length === 0
				? null
				: places.map((place, index) => (
						// biome-ignore lint/suspicious/noArrayIndexKey: the places of one row, in the order of its sides
						<PlaceCommentsView key={index} place={place} handlers={handlers} />
					));
		},
		hunk: (id) => {
			const place = comments.at[hunkKey(path, id)];
			return place ? <PlaceCommentsView place={place} handlers={handlers} /> : null;
		},
	};
}

/**
 * A hunk of a file you can comment on (#444): a line number picks its line (shift extends a range), the `@@` line picks
 * the hunk, and the comments and the box sit under what they are about. Without `handlers` (a comparison, #849) it is
 * only code: nothing to pick, nothing under the rows.
 */
export function CommentedHunkView({
	hunk,
	language,
	path,
	comments,
	handlers,
}: {
	hunk: DiffHunkViewModel;
	language: string | null;
	path: string;
	comments: DiffCommentsViewModel;
	handlers: DiffCommentHandlers | null;
}) {
	if (!handlers) {
		return <DiffHunkView hunk={hunk} language={language} />;
	}
	return (
		<DiffHunkView
			hunk={hunk}
			language={language}
			handlers={{
				onSelectLine: (ref, extend) => handlers.onSelectLine(path, hunk.id, ref, extend),
				onSelectHunk: (id) => handlers.onSelectHunk(path, id),
			}}
			below={belowOf(path, comments, handlers)}
		/>
	);
}
