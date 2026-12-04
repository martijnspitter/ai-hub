import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { createOnboardingAdapter, OnboardingAdapterToken } from "./adapters/onboarding.adapter";
import {
	createDismissOnboardingHandler,
	DismissOnboardingCommand,
} from "./commands/dismiss-onboarding.command";
import {
	createGetOnboardingHandler,
	GetOnboardingCommand,
} from "./commands/get-onboarding.command";
import { OnboardingService, OnboardingServiceToken } from "./services/onboarding.service";

/** Wires the onboarding feature (the "Get started" checklist and the empty states that point to it) into the app. */
export function registerOnboardingFeature(container: Container, bus: CommandBus): void {
	container
		.register(OnboardingAdapterToken, (c) => createOnboardingAdapter(c.resolve(HubApiClientToken)))
		.register(OnboardingServiceToken, (c) => new OnboardingService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(OnboardingAdapterToken);
	bus.register(GetOnboardingCommand, createGetOnboardingHandler(adapter));
	bus.register(DismissOnboardingCommand, createDismissOnboardingHandler(adapter));
}
