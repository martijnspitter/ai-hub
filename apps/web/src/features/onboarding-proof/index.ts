// Public surface of the onboarding-proof feature (#800): the Get started checklist's proof steps (Set up your machine,
// Your agent is running, Test it) and All set, over the hub's read model, and what the workshop's specimens draw them from.

export { onboardingProofFeature } from "./onboarding-proof.feature";
export { proofViewModel } from "./services/proof.mapper";
export type {
	AgentProof,
	OnboardingProof,
	ProofCheck,
	ProofRunner,
	TestProof,
} from "./types/proof.types";
export { AgentStepView } from "./views/agent-step.view";
export { AllSetView } from "./views/all-set.view";
export { MachineStepView } from "./views/machine-step.view";
export { ProofAllSetView } from "./views/proof-all-set.view";
export { ProofStepsView } from "./views/proof-steps.view";
export { type TestStepHandlers, TestStepView } from "./views/test-step.view";
