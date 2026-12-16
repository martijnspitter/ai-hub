import { describe, expect, it } from "vitest";
import { onboardingProofScenario } from "../proof-availability.adapter";

const storing = (value: string | null) => ({ get: () => value });

describe("onboardingProofScenario", () => {
	it("is off in a build without the flag, whatever is stored", () => {
		expect(onboardingProofScenario(storing("ready"), false)).toBeNull();
	});

	it("is off until a scenario is chosen, and for a name it doesn't know", () => {
		expect(onboardingProofScenario(storing(null), true)).toBeNull();
		expect(onboardingProofScenario(storing("nonsense"), true)).toBeNull();
	});

	it("is the chosen scenario where the stand-in is allowed", () => {
		for (const name of ["fresh", "broken", "offline", "ready", "done"] as const) {
			expect(onboardingProofScenario(storing(name), true)).toBe(name);
		}
	});
});
