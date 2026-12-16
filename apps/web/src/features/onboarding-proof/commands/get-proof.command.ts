import { defineReadCommand } from "@/core/commands/read-command";
import type { IProofAdapter } from "../adapters/proof.adapter";
import { onboardingProofLoaded } from "../store/proof.slice";

/** The read of the proof steps (operationId `get_onboarding_proof`). */
export const GetOnboardingProofCommand = defineReadCommand({
	type: "get_onboarding_proof",
	read: (a: IProofAdapter) => a.getProof(),
	store: onboardingProofLoaded,
	returns: true,
});
