import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeSwarmSettingsDraftCommand } from "../commands/change-swarm-settings-draft.command";
import { GetSwarmCommand } from "../commands/get-swarm.command";
import { GetSwarmSettingsCommand } from "../commands/get-swarm-settings.command";
import { ListSwarmsCommand } from "../commands/list-swarms.command";
import type {
	SwarmChannel,
	SwarmList,
	SwarmSettings,
	SwarmSettingsDraft,
} from "../types/swarms.types";

export interface ISwarmsService {
	/** Reads a swarm and its channel's threads. */
	loadChannel(swarmId: string): Promise<CommandResult<SwarmChannel>>;
	/** Reads your agent's live and archived swarms. */
	loadList(): Promise<CommandResult<SwarmList>>;
	/** Reads how your agent's swarms run. */
	loadSettings(): Promise<CommandResult<SwarmSettings>>;
	/** Records what the owner typed into the settings form. */
	changeDraft(scope: string, change: SwarmSettingsDraft): Promise<CommandResult<void>>;
}

export const SwarmsServiceToken = createToken<ISwarmsService>("SwarmsService");

export class SwarmsService implements ISwarmsService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadChannel(swarmId: string): Promise<CommandResult<SwarmChannel>> {
		return this.#bus.execute(GetSwarmCommand({ swarmId }));
	}

	loadList(): Promise<CommandResult<SwarmList>> {
		return this.#bus.execute(ListSwarmsCommand());
	}

	loadSettings(): Promise<CommandResult<SwarmSettings>> {
		return this.#bus.execute(GetSwarmSettingsCommand());
	}

	changeDraft(scope: string, change: SwarmSettingsDraft): Promise<CommandResult<void>> {
		return this.#bus.execute(ChangeSwarmSettingsDraftCommand({ scope, change }));
	}
}
