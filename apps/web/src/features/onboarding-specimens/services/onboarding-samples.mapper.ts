import { type TranslationKey, translate } from "@/core/i18n/translate";
import { type OnboardingProof, proofViewModel } from "@/features/onboarding-proof";
import { sampleProof, sampleRunner } from "./proof-samples.mapper";

/** The moment the specimens are drawn at, so "last seen" reads the same on every machine. */
const NOW = Date.UTC(2026, 11, 16, 10, 30);

const view = (proof: OnboardingProof) =>
	proofViewModel(proof, { now: NOW, draft: null, send: "idle" });

const ready = sampleProof("ready", NOW);
const waiting: OnboardingProof = {
	...ready,
	test: { ...ready.test, stage: "waiting_for_machine" },
};
const pickedUp: OnboardingProof = {
	...ready,
	test: { ...ready.test, stage: "picked_up", runner: sampleRunner },
};
const working: OnboardingProof = {
	...ready,
	test: { ...ready.test, stage: "working", runner: sampleRunner },
};
const stalled = (
	stage: "waiting_for_machine" | "picked_up" | "working",
	reason: "machine_offline" | "session_failed" | "usage_limit",
	error: string | null,
): OnboardingProof => ({
	...ready,
	test: {
		...ready.test,
		stage,
		runner: stage === "waiting_for_machine" ? null : sampleRunner,
		stall: { reason, stage, error, askId: reason === "usage_limit" ? "ask_01sample" : null },
	},
});

const sessionError = "pi exited with status 1: no API key for the model it was started with";

/** What the workshop draws: each proof step ✓ and ✗, the test's stages and a stall for each reason, and All set. */
export function onboardingSpecimens() {
	const proofs = {
		fresh: sampleProof("fresh", NOW),
		broken: sampleProof("broken", NOW),
		offline: sampleProof("offline", NOW),
		ready,
		done: sampleProof("done", NOW),
	};
	const machine = (key: keyof typeof proofs, captionKey: TranslationKey) => ({
		key,
		caption: translate(captionKey),
		step: view(proofs[key]).machine,
	});
	const agent = (key: keyof typeof proofs, captionKey: TranslationKey) => ({
		key,
		caption: translate(captionKey),
		step: view(proofs[key]).agent,
	});
	const test = (key: string, captionKey: TranslationKey, proof: OnboardingProof) => ({
		key,
		caption: translate(captionKey),
		step: view(proof).test,
	});
	return {
		title: translate("onboarding.specimens.title"),
		description: translate("onboarding.specimens.description"),
		machines: [
			machine("fresh", "onboarding.specimens.machine.todo"),
			machine("ready", "onboarding.specimens.machine.done"),
		],
		agents: [
			agent("fresh", "onboarding.specimens.agent.todo"),
			agent("broken", "onboarding.specimens.agent.checks"),
			agent("offline", "onboarding.specimens.agent.offline"),
			agent("ready", "onboarding.specimens.agent.done"),
		],
		tests: [
			test("compose", "onboarding.specimens.test.compose", ready),
			test("waiting", "onboarding.specimens.test.waiting", waiting),
			test("picked-up", "onboarding.specimens.test.pickedUp", pickedUp),
			test("working", "onboarding.specimens.test.working", working),
			test("answered", "onboarding.specimens.test.answered", proofs.done),
			test(
				"stall-offline",
				"onboarding.specimens.test.stallOffline",
				stalled("waiting_for_machine", "machine_offline", null),
			),
			test(
				"stall-failed",
				"onboarding.specimens.test.stallFailed",
				stalled("working", "session_failed", sessionError),
			),
			test(
				"stall-limit",
				"onboarding.specimens.test.stallLimit",
				stalled("working", "usage_limit", null),
			),
		],
		allSet: view(proofs.done).allSet,
		phone: {
			agent: view(proofs.broken).agent,
			test: view(stalled("working", "session_failed", sessionError)).test,
		},
	};
}
