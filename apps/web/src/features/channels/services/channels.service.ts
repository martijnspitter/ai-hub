import { type CommandResult, withQuietFailure } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { GetThreadCommand } from "../commands/get-thread.command";
import { ListChannelsCommand } from "../commands/list-channels.command";
import { ListThreadsCommand } from "../commands/list-threads.command";

export interface IChannelsService {
	loadChannels(): Promise<CommandResult<void>>;
	/** A channel (by name or id) and its threads. */
	loadThreads(channel: string): Promise<CommandResult<void>>;
	loadThread(threadId: string): Promise<CommandResult<void>>;
	/** The threads the sidebar shows under a channel (by id), your unit's or the most active; quietly (#553). */
	loadSidebarThreads(channelId: string): Promise<CommandResult<void>>;
}

export const ChannelsServiceToken = createToken<IChannelsService>("ChannelsService");

export class ChannelsService implements IChannelsService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadChannels(): Promise<CommandResult<void>> {
		return this.#bus.execute(ListChannelsCommand());
	}

	loadThreads(channel: string): Promise<CommandResult<void>> {
		return this.#bus.execute(ListThreadsCommand({ channel }));
	}

	loadSidebarThreads(channelId: string): Promise<CommandResult<void>> {
		return this.#bus.execute(
			withQuietFailure(ListThreadsCommand({ channel: channelId, sidebar: true })),
		);
	}

	loadThread(threadId: string): Promise<CommandResult<void>> {
		return this.#bus.execute(GetThreadCommand({ threadId }));
	}
}
