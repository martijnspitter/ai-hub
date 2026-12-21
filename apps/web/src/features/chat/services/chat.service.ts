import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { GetThreadCommand, ListChannelsCommand, ListThreadsCommand } from "@/features/channels";
import { ListUsersCommand } from "@/features/composer";
import { ListDirectConversationThreadsCommand } from "../commands/list-direct-conversation-threads.command";
import { ListDirectConversationsCommand } from "../commands/list-direct-conversations.command";

/** A space to page back through: a channel or a direct conversation (the one with your agent included), by id. */
export type OlderThreadsSpace =
	| { readonly kind: "channel"; readonly channelId: string }
	| { readonly kind: "direct"; readonly conversationId: string };

export interface IChatService {
	loadConversations(): Promise<CommandResult<unknown>>;
	loadChannels(): Promise<CommandResult<void>>;
	loadPeople(): Promise<CommandResult<void>>;
	/** A channel (by name) and its threads. */
	loadChannel(channel: string): Promise<CommandResult<void>>;
	loadConversation(conversationId: string): Promise<CommandResult<void>>;
	/** A chat's threads: its channel (by name), else its direct conversation (by id); nothing while it has neither. */
	loadSpace(
		channel: string | null,
		conversationId: string | null,
		archived?: boolean,
	): Promise<CommandResult<void>>;
	loadThread(threadId: string): Promise<CommandResult<void>>;
}

export const ChatServiceToken = createToken<IChatService>("ChatService");

export class ChatService implements IChatService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadConversations(): Promise<CommandResult<unknown>> {
		return this.#bus.execute(ListDirectConversationsCommand());
	}

	loadChannels(): Promise<CommandResult<void>> {
		return this.#bus.execute(ListChannelsCommand());
	}

	loadPeople(): Promise<CommandResult<void>> {
		return this.#bus.execute(ListUsersCommand());
	}

	loadChannel(channel: string): Promise<CommandResult<void>> {
		return this.#bus.execute(ListThreadsCommand({ channel }));
	}

	loadConversation(conversationId: string): Promise<CommandResult<void>> {
		return this.#bus.execute(ListDirectConversationThreadsCommand({ conversationId }));
	}

	async loadSpace(
		channel: string | null,
		conversationId: string | null,
		archived = false,
	): Promise<CommandResult<void>> {
		if (channel !== null) {
			const loaded = await this.loadChannel(channel);
			// The "Archived" filter (#287) lists the channel's archived threads on top of the channel itself.
			return archived && loaded.ok
				? this.#bus.execute(ListThreadsCommand({ channel, archived: true }))
				: loaded;
		}
		return conversationId ? this.loadConversation(conversationId) : { ok: true, value: undefined };
	}

	loadThread(threadId: string): Promise<CommandResult<void>> {
		return this.#bus.execute(GetThreadCommand({ threadId }));
	}
}
