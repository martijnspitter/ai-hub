import type { OnboardingProof, TestStage } from "../types/proof.types";
import type { IProofAdapter } from "./proof.adapter";
import { sampleProof, sampleRunner } from "./proof.samples";
import type { ProofScenario } from "./proof-availability.adapter";

/** Each read of a running test moves it one stage on: the stand-in has no events to wait for. */
const nextStage: Readonly<Partial<Record<TestStage, TestStage>>> = {
	waiting_for_machine: "picked_up",
	picked_up: "working",
	working: "answered",
};

/**
 * The stand-in until the hub sends the proof (#800 part 2): a person at one point of the setup (`scenario`), kept in this
 * tab. It posts nothing. The test message "travels" one stage per read; with the agent offline it stalls in the first
 * stage, as the hub would say. `clock` is injectable for tests.
 */
export function createInMemoryProofAdapter(
	scenario: ProofScenario,
	clock: () => number = Date.now,
): IProofAdapter {
	let proof: OnboardingProof = sampleProof(scenario, clock());
	let sentAt = 0;

	function advance(current: OnboardingProof): OnboardingProof {
		const { test } = current;
		const next = nextStage[test.stage];
		if (!next || test.stall) {
			return current;
		}
		if (next !== "answered") {
			return { ...current, test: { ...test, stage: next, runner: sampleRunner } };
		}
		const answeredInSeconds = Math.max(1, Math.round((clock() - sentAt) / 1000));
		const allDone = current.machine.done && current.agent.done;
		return {
			...current,
			test: { ...test, done: true, stage: next, runner: sampleRunner, answeredInSeconds },
			allSet: allDone
				? { hubVersion: "0.4.0", runnerName: sampleRunner.name, harness: "pi" }
				: null,
		};
	}

	return {
		getProof() {
			proof = advance(proof);
			return Promise.resolve(proof);
		},
		sendTestMessage() {
			if (proof.test.stage === "not_started") {
				sentAt = clock();
				const offline = proof.agent.presence !== "online";
				proof = {
					...proof,
					test: {
						...proof.test,
						stage: "waiting_for_machine",
						stall: offline
							? { reason: "machine_offline", stage: "waiting_for_machine", error: null }
							: null,
					},
				};
			}
			return Promise.resolve();
		},
	};
}
