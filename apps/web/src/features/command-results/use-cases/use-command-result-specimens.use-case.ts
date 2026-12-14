import { useMemo } from "react";
import { commandResultSpecimens } from "../services/command-result-samples.mapper";

/** The workshop's specimens of the command result card (#752): sample data only, nothing from the hub. */
export function useCommandResultSpecimens() {
	const viewModel = useMemo(() => commandResultSpecimens(), []);
	return { viewModel, handlers: {} };
}
