import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { GetOnboardingCommand } from "../commands/get-onboarding.command";
import type { Onboarding } from "../types/onboarding.types";

export interface IOnboardingService {
	/** Reads the person's checklist. */
	loadOnboarding(): Promise<CommandResult<Onboarding>>;
}

export const OnboardingServiceToken = createToken<IOnboardingService>("OnboardingService");

export class OnboardingService implements IOnboardingService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadOnboarding(): Promise<CommandResult<Onboarding>> {
		return this.#bus.execute(GetOnboardingCommand());
	}
}
