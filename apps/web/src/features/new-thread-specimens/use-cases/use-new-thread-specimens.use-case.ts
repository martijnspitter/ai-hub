import { useMemo } from "react";
import { newThreadSpecimens } from "../services/new-thread-samples.mapper";

/** The workshop's specimens of the channel without a composer and the New thread form (#769): sample data only. */
export function useNewThreadSpecimens() {
	const viewModel = useMemo(() => newThreadSpecimens(), []);
	return { viewModel, handlers: {} };
}
