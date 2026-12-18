// Public surface of the diff-code feature (#443): a hunk's rows and the view that draws them (used by the diffs feature).

export { diffCodeFeature } from "./diff-code.feature";
export { hunksHeight, toHunkViewModel } from "./services/diff-rows.mapper";
export type {
	DiffHunk,
	DiffHunkViewModel,
	DiffLine,
	DiffMode,
} from "./types/diff-code.types";
export { DiffHunkView } from "./views/diff-hunk.view";
