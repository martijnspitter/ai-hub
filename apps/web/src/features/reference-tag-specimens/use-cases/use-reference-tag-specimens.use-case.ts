import { useMemo } from "react";
import { referenceTagSpecimens } from "../services/reference-tag-samples.mapper";

/** The workshop's reference tag specimens (#729): sample data only. */
export function useReferenceTagSpecimens() {
	const viewModel = useMemo(() => referenceTagSpecimens(), []);
	return { viewModel, handlers: {} };
}
