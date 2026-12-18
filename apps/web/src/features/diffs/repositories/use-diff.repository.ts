import { useSelector } from "react-redux";
import { type DiffViewsRootState, selectDiffView } from "../store/diff-views.slice";
import { type DiffsRootState, selectDiffFailures, selectDiffs } from "../store/diffs.slice";
import type { DiffRecord, DiffViewState } from "../types/diff.types";

/** The diffs read so far, by id. */
export function useDiffsRepository(): Readonly<Record<string, DiffRecord>> {
	return useSelector((state: DiffsRootState) => selectDiffs(state));
}

/** The problem code of the last refused read of each diff, by id. */
export function useDiffFailuresRepository(): Readonly<Record<string, string>> {
	return useSelector((state: DiffsRootState) => selectDiffFailures(state));
}

/** What the person did to one diff in this browser. */
export function useDiffViewRepository(diffId: string): DiffViewState {
	return useSelector((state: DiffViewsRootState) => selectDiffView(state, diffId));
}
