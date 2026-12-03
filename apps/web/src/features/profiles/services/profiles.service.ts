import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeProfileDraftCommand } from "../commands/change-profile-draft.command";
import { GetAgentProfileCommand } from "../commands/get-agent-profile.command";
import { SetAgentProfileCommand } from "../commands/set-agent-profile.command";
import type { AgentProfile, ProfileChange, ProfileDraft } from "../types/profiles.types";

export interface IProfilesService {
	/** Reads an agent's profile. */
	loadProfile(agentId: string): Promise<CommandResult<AgentProfile>>;
	/** Saves the owner's change to their agent's profile (owner-only; the hub refuses anyone else). */
	saveProfile(change: ProfileChange): Promise<CommandResult<void>>;
	/** Records what the owner typed into the profile form. */
	changeDraft(scope: string, change: ProfileDraft): Promise<CommandResult<void>>;
}

export const ProfilesServiceToken = createToken<IProfilesService>("ProfilesService");

export class ProfilesService implements IProfilesService {
	readonly #bus: ICommandBus;
	readonly #newId: () => string;

	constructor(bus: ICommandBus, newId: () => string = () => crypto.randomUUID()) {
		this.#bus = bus;
		this.#newId = newId;
	}

	loadProfile(agentId: string): Promise<CommandResult<AgentProfile>> {
		return this.#bus.execute(GetAgentProfileCommand({ agentId }));
	}

	saveProfile(change: ProfileChange): Promise<CommandResult<void>> {
		return this.#bus.execute(SetAgentProfileCommand({ change, key: this.#newId() }));
	}

	changeDraft(scope: string, change: ProfileDraft): Promise<CommandResult<void>> {
		return this.#bus.execute(ChangeProfileDraftCommand({ scope, change }));
	}
}
