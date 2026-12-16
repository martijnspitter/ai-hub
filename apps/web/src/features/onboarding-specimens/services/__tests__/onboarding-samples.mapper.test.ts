import { describe, expect, it } from "vitest";
import { onboardingSpecimens } from "../onboarding-samples.mapper";

describe("onboardingSpecimens", () => {
	const specimens = onboardingSpecimens();

	it("draws each step ✓ and ✗", () => {
		expect(specimens.machines.map((s) => s.step.state)).toEqual(["todo", "done"]);
		expect(specimens.agents.map((s) => s.step.state)).toEqual([
			"todo",
			"problem",
			"problem",
			"done",
		]);
	});

	it("draws every stage and one stall for each reason", () => {
		expect(specimens.tests.map((s) => s.key)).toEqual([
			"compose",
			"waiting",
			"picked-up",
			"working",
			"answered",
			"stall-offline",
			"stall-failed",
			"stall-limit",
		]);
		const stalls = specimens.tests.flatMap((s) => (s.step.stall ? [s.step.stall.reason] : []));
		expect(stalls).toEqual(["machine_offline", "session_failed", "usage_limit"]);
	});

	it("draws All set and a phone's width at a fixed moment", () => {
		expect(specimens.allSet?.facts.map((f) => f.value)).toEqual(["0.4.0", "adam-laptop", "pi"]);
		expect(specimens.agents[2]?.step.lastSeen).toBe("Last seen 14 min ago");
		expect(specimens.phone.agent.state).toBe("problem");
		expect(specimens.phone.test.stall?.reason).toBe("session_failed");
	});
});
