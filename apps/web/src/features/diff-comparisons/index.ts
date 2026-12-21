// Public surface of the diff comparisons feature (#849): the picker and the notices the diff view draws, what it needs
// to know of a comparison, and the use case that keeps them.

export { diffComparisonsFeature } from "./diff-comparisons.feature";
export { toDiffComparisonViewModel } from "./services/diff-comparison.mapper";
export type {
	ComparisonFailure,
	DiffComparisonHandlers,
	DiffComparisonViewModel,
} from "./types/diff-comparison.types";
export { noComparison } from "./types/diff-comparison.types";
export { useDiffComparison } from "./use-cases/use-diff-comparison.use-case";
export { DiffComparisonNoticeView } from "./views/diff-comparison-notice.view";
export { DiffComparisonPickerView } from "./views/diff-comparison-picker.view";
