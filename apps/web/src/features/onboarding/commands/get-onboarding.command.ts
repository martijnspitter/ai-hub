import { defineReadCommand } from "@/core/commands/read-command";
import type { IOnboardingAdapter } from "../adapters/onboarding.adapter";
import { onboardingLoaded } from "../store/onboarding.slice";

/** operationId `get_onboarding`. */
export const GetOnboardingCommand = defineReadCommand({
	type: "get_onboarding",
	read: (a: IOnboardingAdapter) => a.getOnboarding(),
	store: onboardingLoaded,
	returns: true,
});
