import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { onboardingProofActions } from "./actions/onboarding-proof.action";
import { createInMemoryProofAdapter } from "./adapters/in-memory-proof.adapter";
import { ProofAdapterToken } from "./adapters/proof.adapter";
import { onboardingProofScenario } from "./adapters/proof-availability.adapter";
import {
	ChangeTestMessageCommand,
	changeTestMessageHandler,
} from "./commands/change-test-message.command";
import { GetOnboardingProofCommand } from "./commands/get-proof.command";
import {
	createTestOnboardingHandler,
	TestOnboardingCommand,
} from "./commands/test-onboarding.command";
import { ProofService, ProofServiceToken } from "./services/proof.service";
import { onboardingProofReducer } from "./store/proof.slice";

/** Wires the proof steps' adapter, service and command handlers into the app container and bus. */
function registerOnboardingProofFeature(container: Container, bus: CommandBus): void {
	// The hub doesn't send the proof steps yet (#800 part 2): until it does, a stand-in answers, and only where
	// `onboardingProofScenario` turns the steps on.
	container
		.register(ProofAdapterToken, () =>
			createInMemoryProofAdapter(onboardingProofScenario() ?? "ready"),
		)
		.register(ProofServiceToken, (c) => new ProofService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(ProofAdapterToken);
	bus
		.register(GetOnboardingProofCommand, GetOnboardingProofCommand.handler(adapter))
		.register(TestOnboardingCommand, createTestOnboardingHandler(adapter))
		.register(ChangeTestMessageCommand, changeTestMessageHandler);
}

/**
 * The proof steps of the Get started checklist (#800): Set up your machine, Your agent is running and Test it, then All
 * set. The hub doesn't send their read model yet; a stand-in answers where the steps are on (dev server and e2e build),
 * and the page shows nothing of them elsewhere. Part 2 swaps the adapter for the hub's API.
 */
export const onboardingProofFeature = defineFeature({
	name: "onboarding-proof",
	reducers: { onboardingProof: onboardingProofReducer },
	actions: [...onboardingProofActions],
	register: ({ container, bus }) => registerOnboardingProofFeature(container, bus),
});
