import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { createProofAdapter, ProofAdapterToken } from "./adapters/proof.adapter";
import {
	ChangeTestMessageCommand,
	changeTestMessageHandler,
} from "./commands/change-test-message.command";
import { GetOnboardingProofCommand } from "./commands/get-proof.command";
import { ProofService, ProofServiceToken } from "./services/proof.service";
import { onboardingProofReducer } from "./store/proof.slice";
import { proofEventTypes } from "./store/proof-events";

/** Wires the proof steps' adapter, service and command handlers into the app container and bus. */
function registerOnboardingProofFeature(container: Container, bus: CommandBus): void {
	container
		.register(ProofAdapterToken, (c) => createProofAdapter(c.resolve(HubApiClientToken)))
		.register(ProofServiceToken, (c) => new ProofService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(ProofAdapterToken);
	bus
		.register(GetOnboardingProofCommand, GetOnboardingProofCommand.handler(adapter))
		.register(ChangeTestMessageCommand, changeTestMessageHandler);
}

/**
 * The proof steps of the Get started checklist (#800): Set up your machine, Your agent is running and Test it, then All
 * set, from the hub's read model (`get_onboarding_proof`). The test is a normal message from the person to their
 * agent; the page reads the proof again when an event that can change it arrives, and when the person comes back.
 */
export const onboardingProofFeature = defineFeature({
	name: "onboarding-proof",
	reducers: { onboardingProof: onboardingProofReducer },
	eventTypes: proofEventTypes,
	register: ({ container, bus }) => registerOnboardingProofFeature(container, bus),
});
