import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IOnboardingAdapter } from "../adapters/onboarding.adapter";

/**
 * operationId `dismiss_onboarding` (owner-only). The checklist is dismissed in the store when `onboarding.dismissed`
 * arrives on the event stream, never from here.
 */
export const DismissOnboardingCommand = defineCommand<void, void>("dismiss_onboarding", "remote");

export function createDismissOnboardingHandler(
	adapter: IOnboardingAdapter,
): CommandHandler<ReturnType<typeof DismissOnboardingCommand>> {
	return async (command) => {
		await adapter.dismissOnboarding(idempotencyKeyOf(command));
	};
}
