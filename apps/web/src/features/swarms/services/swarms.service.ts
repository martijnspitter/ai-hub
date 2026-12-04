import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeSwarmSettingsDraftCommand } from "../commands/change-swarm-settings-draft.command";
import { GetSwarmCommand } from "../commands/get-swarm.command";
import { GetSwarmSettingsCommand } from "../commands/get-swarm-settings.command";
import { SetSwarmSettingsCommand } from "../commands/set-swarm-settings.command";
import type {
	SwarmChannel,
	SwarmSettings,
	SwarmSettingsChange,
	SwarmSettingsDraft,
} from "../types/swarms.types";

export interface ISwarmsService {
	/** Reads a swarm and its channel's threads. */
	loadChannel(swarmId: string): Promise<CommandResult<SwarmChannel>>;
	/** Reads how your agent's swarms run. */
	loadSettings(): Promise<CommandResult<SwarmSettings>>;
	/** Saves the owner's change (owner-only; the hub refuses anyone else). */
	saveSettings(change: SwarmSettingsChange): Promise<CommandResult<void>>;
	/** Records what the owner typed into the settings form. */
	changeDraft(scope: string, change: SwarmSettingsDraft): Promise<CommandResult<void>>;
}

export const SwarmsServiceToken = createToken<ISwarmsService>("SwarmsService");

export class SwarmsService implements ISwarmsService {
	readonly #bus: ICommandBus;
	readonly #newId: () => string;

	constructor(bus: ICommandBus, newId: () => string = () => crypto.randomUUID()) {
		this.#bus = bus;
		this.#newId = newId;
	}

	loadChannel(swarmId: string): Promise<CommandResult<SwarmChannel>> {
		return this.#bus.execute(GetSwarmCommand({ swarmId }));
	}

	loadSettings(): Promise<CommandResult<SwarmSettings>> {
		return this.#bus.execute(GetSwarmSettingsCommand());
	}

	saveSettings(change: SwarmSettingsChange): Promise<CommandResult<void>> {
		return this.#bus.execute(SetSwarmSettingsCommand({ change, key: this.#newId() }));
	}

	changeDraft(scope: string, change: SwarmSettingsDraft): Promise<CommandResult<void>> {
		return this.#bus.execute(ChangeSwarmSettingsDraftCommand({ scope, change }));
	}
}
