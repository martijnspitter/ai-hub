import { useOnboardingProofRepository } from "../repositories/use-proof.repository";
import { allSetOf } from "../services/proof.mapper";

/** All set (#800): what is running, once the hub says the three proof steps are done. */
export function useProofAllSet() {
	const proof = useOnboardingProofRepository();
	return { viewModel: { allSet: proof ? allSetOf(proof) : null }, handlers: {} };
}
