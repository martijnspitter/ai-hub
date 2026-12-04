import { useSelector } from "react-redux";
import {
	type OnboardingRootState,
	selectOnboarding,
	selectOnboardingChanges,
} from "../store/onboarding.slice";
import type { Onboarding } from "../types/onboarding.types";

/** The checklist as last read, or null. */
export function useOnboardingRepository(): Onboarding | null {
	return useSelector((state: OnboardingRootState) => selectOnboarding(state));
}

/** How many events that can change it arrived: when it moves, the checklist is read again. */
export function useOnboardingChangesRepository(): number {
	return useSelector((state: OnboardingRootState) => selectOnboardingChanges(state));
}
