import { defineAction } from "@/core/actions/action";
import { TestOnboardingCommand } from "../commands/test-onboarding.command";

/**
 * `onboarding.sendTest` sends the first message of the Test it step to the person's own agent. It needs the message
 * (`body`) from the page, so it never shows in the command centre.
 */
export const onboardingProofActions = [
	defineAction({
		id: "onboarding.sendTest",
		group: "app",
		label: "actions.onboarding.sendTest",
		where: "global",
		command: ({ data }) => {
			const body = data.body?.trim();
			return body ? TestOnboardingCommand({ body }) : null;
		},
	}),
];
