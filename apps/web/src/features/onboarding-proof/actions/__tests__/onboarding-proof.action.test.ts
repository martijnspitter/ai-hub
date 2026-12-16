import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { TestOnboardingCommand } from "../../commands/test-onboarding.command";
import { onboardingProofActions } from "../onboarding-proof.action";

const [sendTest] = onboardingProofActions;

describe("onboarding.sendTest", () => {
	it("sends the trimmed message the page gives it", () => {
		expect(sendTest?.command(contextOf({ body: "  Hello!  " }))).toEqual(
			TestOnboardingCommand({ body: "Hello!" }),
		);
	});

	it("is not available without a message", () => {
		expect(sendTest?.command(emptyActionContext)).toBeNull();
		expect(sendTest?.command(contextOf({ body: "  " }))).toBeNull();
	});
});
