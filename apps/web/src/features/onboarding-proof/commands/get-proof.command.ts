import { defineReadCommand } from "@/core/commands/read-command";
import type { IProofAdapter } from "../adapters/proof.adapter";
import { onboardingProofLoaded } from "../store/proof.slice";

/** The read of the proof steps (a stand-in until #800 part 2 adds the operation). */
export const GetOnboardingProofCommand = defineReadCommand({
	type: "get_onboarding_proof",
	read: (a: IProofAdapter) => a.getProof(),
	store: onboardingProofLoaded,
	returns: true,
});
