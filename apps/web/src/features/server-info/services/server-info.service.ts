import { type CommandResult, withQuietFailure } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { GetServerInfoCommand } from "../commands/get-server-info.command";
import type { ServerInfo } from "../types/server-info.types";

export interface IServerInfoService {
	load(): Promise<CommandResult<ServerInfo>>;
	/** The same read in the background: a failure raises no notice (the connection badge is the signal). */
	loadQuietly(): Promise<CommandResult<ServerInfo>>;
}

export const ServerInfoServiceToken = createToken<IServerInfoService>("ServerInfoService");

export class ServerInfoService implements IServerInfoService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	load(): Promise<CommandResult<ServerInfo>> {
		return this.#bus.execute(GetServerInfoCommand());
	}

	loadQuietly(): Promise<CommandResult<ServerInfo>> {
		return this.#bus.execute(withQuietFailure(GetServerInfoCommand()));
	}
}
