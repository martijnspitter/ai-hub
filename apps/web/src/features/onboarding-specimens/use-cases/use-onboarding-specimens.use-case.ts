import { useMemo } from "react";
import { onboardingSpecimens } from "../services/onboarding-samples.mapper";

/** The workshop's specimens of the proof steps (#800): sample data only. */
export function useOnboardingSpecimens() {
	const viewModel = useMemo(() => onboardingSpecimens(), []);
	return { viewModel, handlers: {} };
}
