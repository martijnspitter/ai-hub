import { createStorageAdapter } from "@/core/adapters/storage.adapter";

/** The stand-in's scenarios: what the hub would say about a person at each point of the setup. */
const proofScenarios = ["fresh", "broken", "offline", "ready", "done"] as const;
export type ProofScenario = (typeof proofScenarios)[number];

/** The storage key that turns the proof steps on (`ai-hub:onboarding-proof`) and names the scenario. */
const scenarioKey = "onboarding-proof";

/**
 * The scenario of the proof steps' stand-in, or null when they are off. The hub doesn't send them yet (#800 part 2), so
 * the stand-in must not reach people who would trust it with their setup: it exists only in the dev server and in the e2e
 * build (`VITE_ONBOARDING_PROOF=1`, as the workshop is), and only a person (or a spec) who sets the key
 * (`localStorage["ai-hub:onboarding-proof"] = "ready"`) sees it. Part 2 removes this, the stand-in and the key.
 */
export function onboardingProofScenario(
	storage: Pick<ReturnType<typeof createStorageAdapter>, "get"> = createStorageAdapter(),
	enabled: boolean = import.meta.env.DEV || Boolean(import.meta.env.VITE_ONBOARDING_PROOF),
): ProofScenario | null {
	if (!enabled) {
		return null;
	}
	const value = storage.get(scenarioKey);
	return proofScenarios.find((scenario) => scenario === value) ?? null;
}
