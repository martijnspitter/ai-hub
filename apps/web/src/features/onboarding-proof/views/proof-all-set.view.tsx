import { useProofAllSet } from "../use-cases/use-proof-all-set.use-case";
import { AllSetView } from "./all-set.view";

/** All set, once the hub says the proof steps are done; nothing before. */
export function ProofAllSetView() {
	const { viewModel } = useProofAllSet();
	return viewModel.allSet ? <AllSetView allSet={viewModel.allSet} /> : null;
}
