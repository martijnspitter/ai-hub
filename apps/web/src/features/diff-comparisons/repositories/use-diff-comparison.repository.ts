import { useSelector } from "react-redux";
import {
	type DiffComparisonsRootState,
	selectDiffComparison,
} from "../store/diff-comparisons.slice";
import type { DiffComparisonState } from "../types/diff-comparison.types";

/** What the diff on screen keeps about comparing it with an earlier version. */
export function useDiffComparisonRepository(diffId: string): DiffComparisonState {
	return useSelector((state: DiffComparisonsRootState) => selectDiffComparison(state, diffId));
}
