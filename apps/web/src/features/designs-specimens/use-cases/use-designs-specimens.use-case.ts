import { useMemo } from "react";
import { designSpecimens } from "../services/design-samples.mapper";

/** The workshop's specimens of designs (#786): sample data only. */
export function useDesignsSpecimens() {
	const viewModel = useMemo(() => designSpecimens(), []);
	return { viewModel, handlers: {} };
}
