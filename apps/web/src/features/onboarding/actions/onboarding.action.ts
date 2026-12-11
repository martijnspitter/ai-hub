import { defineAction } from "@/core/actions/action";
import { DismissOnboardingCommand } from "../commands/dismiss-onboarding.command";

/** `onboarding.dismiss` hides the person's "Get started" checklist for good (the page stays reachable). */
export const onboardingActions = [
	defineAction({
		id: "onboarding.dismiss",
		group: "app",
		label: "actions.onboarding.dismiss",
		where: "global",
		command: () => DismissOnboardingCommand(),
	}),
];
