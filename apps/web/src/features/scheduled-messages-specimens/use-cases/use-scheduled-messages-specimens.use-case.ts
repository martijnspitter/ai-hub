import { useMemo } from "react";
import { scheduledSpecimens } from "../services/scheduled-samples.mapper";

/** The workshop's specimens of Send later (#309): sample data only. */
export function useScheduledMessagesSpecimens() {
	const viewModel = useMemo(() => scheduledSpecimens(), []);
	return { viewModel, handlers: {} };
}
