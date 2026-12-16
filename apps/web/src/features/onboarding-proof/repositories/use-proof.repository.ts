import { useSelector } from "react-redux";
import {
	type OnboardingProofRootState,
	selectOnboardingProof,
	selectProofChanges,
	selectProofMe,
	selectTestMessageDraft,
} from "../store/proof.slice";
import type { OnboardingProof, ProofMe } from "../types/proof.types";

/** The proof as last read, or null. */
export function useOnboardingProofRepository(): OnboardingProof | null {
	return useSelector((state: OnboardingProofRootState) => selectOnboardingProof(state));
}

/** What was typed in the test message's field on a page, or null: it shows the hub's suggestion. */
export function useTestMessageDraftRepository(scope: string): string | null {
	return useSelector((state: OnboardingProofRootState) => selectTestMessageDraft(state, scope));
}

/** You and your agent (null before the bootstrap): who the test message is from and to. */
export function useProofMeRepository(): ProofMe | null {
	return useSelector(selectProofMe);
}

/** How many events that can change the proof arrived: when it moves, the proof is read again. */
export function useProofChangesRepository(): number {
	return useSelector((state: OnboardingProofRootState) => selectProofChanges(state));
}
