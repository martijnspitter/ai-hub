import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type { OnboardingProof, ProofRunner } from "../types/proof.types";

type ApiProof = components["schemas"]["OnboardingProof"];
type ApiRunner = components["schemas"]["OnboardingRunnerRef"];

/**
 * The port of the proof steps (#800). Sending the test message isn't here: it is a normal message from the person to
 * their agent, which the chat's own commands post (`conversation.start`, `message.send`).
 */
export interface IProofAdapter {
	/** What the hub says about the machine, the agent's presence and checks, and the test message (`get_onboarding_proof`). */
	getProof(): Promise<OnboardingProof>;
}

export const ProofAdapterToken = createToken<IProofAdapter>("OnboardingProofAdapter");

const toRunner = (runner: ApiRunner | undefined): ProofRunner | null =>
	runner ? { id: runner.id, name: runner.name } : null;

/** The read model as the web knows it: absent objects are null, every `done` is the hub's. */
export function toOnboardingProof(proof: ApiProof): OnboardingProof {
	const { machine, agent, test, all_set: allSet } = proof;
	return {
		machine: {
			done: machine.done,
			installCommand: machine.install_command,
			cliSignedIn: machine.cli_signed_in,
			runnerRegistered: machine.runner_registered,
		},
		agent: {
			done: agent.done,
			runner: toRunner(agent.runner),
			presence: agent.presence,
			lastSeenAt: agent.last_seen_at,
			harness: agent.harness,
			checks: agent.checks.map((check) => ({
				key: check.key,
				ok: check.ok,
				detail: check.detail,
				fix: check.fix,
			})),
		},
		test: {
			done: test.done,
			stage: test.stage,
			stall: test.stall
				? {
						reason: test.stall.reason,
						stage: test.stall.stage,
						error: test.stall.error,
						askId: test.stall.ask_id,
					}
				: null,
			suggestedBody: test.suggested_body,
			runner: toRunner(test.runner),
			answeredInSeconds: test.answered_in_seconds,
		},
		allSet: allSet
			? { hubVersion: allSet.hub_version, runnerName: allSet.runner_name, harness: allSet.harness }
			: null,
	};
}

export function createProofAdapter(client: HubApiClient): IProofAdapter {
	return {
		async getProof() {
			return toOnboardingProof(await unwrap(client.GET("/me/onboarding/proof")));
		},
	};
}
