import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeProfileDraftCommand } from "../commands/change-profile-draft.command";
import { GetAgentProfileCommand } from "../commands/get-agent-profile.command";
import { ListAgentDirectoryCommand } from "../commands/list-agent-directory.command";
import type { AgentFilter, AgentProfile, ProfileDraft } from "../types/profiles.types";

export interface IProfilesService {
	/** Reads an agent's profile. */
	loadProfile(agentId: string): Promise<CommandResult<AgentProfile>>;
	/** Reads the agents directory, narrowed by the filter. */
	loadDirectory(filter: AgentFilter): Promise<CommandResult<AgentProfile[]>>;
	/** Records what the owner typed into the profile form. */
	changeDraft(scope: string, change: ProfileDraft): Promise<CommandResult<void>>;
}

export const ProfilesServiceToken = createToken<IProfilesService>("ProfilesService");

export class ProfilesService implements IProfilesService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadProfile(agentId: string): Promise<CommandResult<AgentProfile>> {
		return this.#bus.execute(GetAgentProfileCommand({ agentId }));
	}

	loadDirectory(filter: AgentFilter): Promise<CommandResult<AgentProfile[]>> {
		return this.#bus.execute(ListAgentDirectoryCommand(filter));
	}

	changeDraft(scope: string, change: ProfileDraft): Promise<CommandResult<void>> {
		return this.#bus.execute(ChangeProfileDraftCommand({ scope, change }));
	}
}
