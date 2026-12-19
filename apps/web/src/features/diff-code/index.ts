// Public surface of the diff-code feature (#443): a diff's document (the content of the artifact, and how it is read from
// the hub's JSON) and a hunk's rows with the view that draws them (used by the diffs and diff-card features).

export {
	collapseReasonOf,
	fileStatusOf,
	sourceKindOf,
	toDiffDocument,
} from "./adapters/diff-document.adapter";
export { diffCodeFeature } from "./diff-code.feature";
export { toNewerVersionBanner, toOmittedBanner } from "./services/diff-banners.mapper";
export {
	isCollapsed,
	signed,
	sortedFiles,
	toNote,
	toStatus,
	toTreeRows,
} from "./services/diff-files.mapper";
export {
	hunkId,
	hunkOfLine,
	hunksHeight,
	toHunkViewModel,
} from "./services/diff-rows.mapper";
export type {
	DiffBannerViewModel,
	DiffHunkViewModel,
	DiffLineRef,
	DiffMode,
	DiffNoteViewModel,
	DiffTreeRowViewModel,
} from "./types/diff-code.types";
export type {
	DiffCollapseReason,
	DiffDocument,
	DiffFile,
	DiffFileStatus,
	DiffSourceKind,
} from "./types/diff-document.types";
export { DiffBannerView } from "./views/diff-banner.view";
export type { DiffHunkBelow } from "./views/diff-hunk.view";
export { DiffHunkView } from "./views/diff-hunk.view";
