import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IOnboardingAdapter } from "../adapters/onboarding.adapter";
import { onboardingLoaded } from "../store/onboarding.slice";
import type { Onboarding } from "../types/onboarding.types";

/** operationId `get_onboarding`. */
export const GetOnboardingCommand = defineCommand<void, Onboarding>("get_onboarding", "remote");

export function createGetOnboardingHandler(
	adapter: IOnboardingAdapter,
): CommandHandler<ReturnType<typeof GetOnboardingCommand>> {
	return async (_command, { dispatch }) => {
		const onboarding = await adapter.getOnboarding();
		dispatch(onboardingLoaded(onboarding));
		return onboarding;
	};
}
