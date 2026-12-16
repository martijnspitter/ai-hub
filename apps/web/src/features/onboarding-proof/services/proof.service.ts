import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeTestMessageCommand } from "../commands/change-test-message.command";
import { GetOnboardingProofCommand } from "../commands/get-proof.command";
import type { OnboardingProof } from "../types/proof.types";

export interface IProofService {
	/** Reads what the hub says about the machine, the agent and the test message. */
	loadProof(): Promise<CommandResult<OnboardingProof>>;
	/** Keeps what the person typed in the test message's field, for the page's view scope. */
	changeDraft(scope: string, body: string): Promise<CommandResult<void>>;
}

export const ProofServiceToken = createToken<IProofService>("ProofService");

export class ProofService implements IProofService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadProof(): Promise<CommandResult<OnboardingProof>> {
		return this.#bus.execute(GetOnboardingProofCommand());
	}

	changeDraft(scope: string, body: string): Promise<CommandResult<void>> {
		return this.#bus.execute(ChangeTestMessageCommand({ scope, body }));
	}
}
