import { describe, expect, it } from "vitest";
import { emptyActionContext } from "@/core/actions/action";
import { DismissOnboardingCommand } from "../../commands/dismiss-onboarding.command";
import { onboardingActions } from "../onboarding.action";

const [dismiss] = onboardingActions;

describe("onboarding.dismiss", () => {
	it("runs the dismiss_onboarding command", () => {
		expect(dismiss?.command(emptyActionContext)).toEqual(DismissOnboardingCommand());
	});
});
