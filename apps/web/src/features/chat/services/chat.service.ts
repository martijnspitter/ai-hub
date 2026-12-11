import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { GetThreadCommand, ListChannelsCommand, ListThreadsCommand } from "@/features/channels";
import { ChangeDraftCommand } from "../commands/change-draft.command";
import { ListDirectConversationThreadsCommand } from "../commands/list-direct-conversation-threads.command";
import { ListDirectConversationsCommand } from "../commands/list-direct-conversations.command";
import { ListUsersCommand } from "../commands/list-users.command";
import { RestoreDraftCommand } from "../commands/restore-draft.command";
import type { Draft } from "../types/chat.types";

/**
 * Where a message goes: a channel (by id), a direct conversation, or the conversation with your own agent, which is
 * started (with `partnerHandle`) by its first message.
 */
export type SendTarget =
	| { readonly kind: "channel"; readonly channelId: string }
	| { readonly kind: "direct"; readonly conversationId: string }
	| {
			readonly kind: "self";
			readonly conversationId: string | null;
			readonly partnerHandle: string;
	  };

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
	/** The person typed into the composer of a view scope, moved its caret or picked a suggestion. */
	changeDraft(scope: string, change: Partial<Draft>, persistKey?: string): Promise<void>;
	/** A composer opened: brings back the text kept for its key before a reload. */
	loadSavedDraft(scope: string, persistKey: string): Promise<void>;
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

	async changeDraft(scope: string, change: Partial<Draft>, persistKey?: string): Promise<void> {
		await this.#bus.execute(
			ChangeDraftCommand(persistKey ? { scope, change, persistKey } : { scope, change }),
		);
	}

	async loadSavedDraft(scope: string, persistKey: string): Promise<void> {
		await this.#bus.execute(RestoreDraftCommand({ scope, persistKey }));
	}
}
