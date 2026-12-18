import { useMemo } from "react";
import { diffSpecimens } from "../services/diff-samples.mapper";

/** The workshop's specimens of the diff view (#443): sample data only. */
export function useDiffsSpecimens() {
	const viewModel = useMemo(() => diffSpecimens(), []);
	return { viewModel, handlers: {} };
}
