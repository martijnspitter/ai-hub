import { useSelector } from "react-redux";
import { onboardingProofScenario } from "../adapters/proof-availability.adapter";
import {
	type OnboardingProofRootState,
	selectOnboardingProof,
	selectTestMessageDraft,
} from "../store/proof.slice";
import type { OnboardingProof } from "../types/proof.types";

/** The proof as last read, or null. */
export function useOnboardingProofRepository(): OnboardingProof | null {
	return useSelector((state: OnboardingProofRootState) => selectOnboardingProof(state));
}

/** What was typed in the test message's field on a page, or null: it shows the hub's suggestion. */
export function useTestMessageDraftRepository(scope: string): string | null {
	return useSelector((state: OnboardingProofRootState) => selectTestMessageDraft(state, scope));
}

/** Whether the page shows the proof steps (see `proof-availability.adapter.ts`): a fact of the build and the browser. */
export function useProofAvailableRepository(): boolean {
	return onboardingProofScenario() !== null;
}
