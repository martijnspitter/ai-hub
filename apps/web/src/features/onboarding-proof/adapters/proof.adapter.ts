import { createToken } from "@/core/di/container";
import type { OnboardingProof } from "../types/proof.types";

/**
 * The port of the proof steps (#800). Part 2 of #800 implements it over the hub's API (the read model is
 * `OnboardingProof`; the test message is a normal `post_message` to My agent) and replaces the stand-in.
 */
export interface IProofAdapter {
	/** What the hub says about the machine, the agent's presence and checks, and the test message. */
	getProof(): Promise<OnboardingProof>;
	/** Sends the first message to the person's own agent, as them. */
	sendTestMessage(body: string, idempotencyKey: string): Promise<void>;
}

export const ProofAdapterToken = createToken<IProofAdapter>("OnboardingProofAdapter");
