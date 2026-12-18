import { useSelector } from "react-redux";
import type { DiffDocument } from "@/features/diff-code";
import { type DiffViewsRootState, selectDiffView } from "../store/diff-views.slice";
import { type DiffsRootState, selectDiffDocuments, selectDiffFailures } from "../store/diffs.slice";
import type { DiffViewState } from "../types/diff.types";

/** The diff documents read so far, by artifact id. */
export function useDiffDocumentsRepository(): Readonly<Record<string, DiffDocument>> {
	return useSelector((state: DiffsRootState) => selectDiffDocuments(state));
}

/** The problem code of the last refused read of each diff, by id. */
export function useDiffFailuresRepository(): Readonly<Record<string, string>> {
	return useSelector((state: DiffsRootState) => selectDiffFailures(state));
}

/** What the person did to one diff in this browser. */
export function useDiffViewRepository(diffId: string): DiffViewState {
	return useSelector((state: DiffViewsRootState) => selectDiffView(state, diffId));
}
