import { useMemo } from "react";
import { machinesSpecimens } from "../services/machines-samples.mapper";

/** The workshop's specimens of a machine's row (#813): sample data only. */
export function useMachinesSpecimens() {
	const viewModel = useMemo(() => machinesSpecimens(), []);
	return { viewModel, handlers: {} };
}
