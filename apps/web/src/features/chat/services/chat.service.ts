import { type AnyCommand, type CommandResult, withIdempotencyKey } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { GetThreadCommand, ListChannelsCommand, ListThreadsCommand } from "@/features/channels";
import { ChangeDraftCommand } from "../commands/change-draft.command";
import { CreateDirectConversationCommand } from "../commands/create-direct-conversation.command";
import { DiscardPendingMessageCommand } from "../commands/discard-pending-message.command";
import { ListDirectConversationThreadsCommand } from "../commands/list-direct-conversation-threads.command";
import { ListDirectConversationsCommand } from "../commands/list-direct-conversations.command";
import { ListUsersCommand } from "../commands/list-users.command";
import { PostDirectMessageCommand } from "../commands/post-direct-message.command";
import { PostMessageCommand } from "../commands/post-message.command";
import { ReplyToThreadCommand } from "../commands/reply-to-thread.command";
import { SettlePendingMessageCommand } from "../commands/settle-pending-message.command";
import { ToggleThreadListCommand } from "../commands/toggle-thread-list.command";
import type { Actor, Draft } from "../types/chat.types";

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

export interface SendRequest {
	readonly target: SendTarget;
	/** Reply in this thread; null starts a new one. */
	readonly threadId: string | null;
	readonly body: string;
	readonly author: Actor;
	/** Retrying a refused message sends it again with its first idempotency key. */
	readonly clientId?: string;
}

export interface IChatService {
	loadConversations(): Promise<CommandResult<void>>;
	loadChannels(): Promise<CommandResult<void>>;
	loadPeople(): Promise<CommandResult<void>>;
	/** A channel (by name) and its threads. */
	loadChannel(channel: string): Promise<CommandResult<void>>;
	loadConversation(conversationId: string): Promise<CommandResult<void>>;
	/** A chat's threads: its channel (by name), else its direct conversation (by id); nothing while it has neither. */
	loadSpace(channel: string | null, conversationId: string | null): Promise<CommandResult<void>>;
	/** The next page of a space's older threads, after `cursor` (from the page before). */
	loadOlderThreads(space: OlderThreadsSpace, cursor: string): Promise<CommandResult<void>>;
	loadThread(threadId: string): Promise<CommandResult<void>>;
	/** Starts (or continues) the conversation with exactly these handles; resolves to its id. */
	startConversation(handles: readonly string[]): Promise<CommandResult<string>>;
	/** Posts a message: it shows at once, and stays with its problem if the hub refuses it. */
	send(request: SendRequest): Promise<CommandResult<string>>;
	discard(clientId: string): Promise<void>;
	/** The person typed into the composer of a view scope, moved its caret or picked a suggestion. */
	changeDraft(scope: string, change: Partial<Draft>): Promise<void>;
	/** Hides or shows the thread list beside the open thread of a chat view scope (`[`). */
	toggleThreadList(scope: string): Promise<void>;
}

export const ChatServiceToken = createToken<IChatService>("ChatService");

export class ChatService implements IChatService {
	readonly #bus: ICommandBus;
	readonly #newId: () => string;

	constructor(bus: ICommandBus, newId: () => string = () => crypto.randomUUID()) {
		this.#bus = bus;
		this.#newId = newId;
	}

	loadConversations(): Promise<CommandResult<void>> {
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
	): Promise<CommandResult<void>> {
		if (channel !== null) {
			return this.loadChannel(channel);
		}
		return conversationId ? this.loadConversation(conversationId) : { ok: true, value: undefined };
	}

	loadOlderThreads(space: OlderThreadsSpace, cursor: string): Promise<CommandResult<void>> {
		return this.#bus.execute(
			space.kind === "channel"
				? ListThreadsCommand({ channel: space.channelId, after: cursor })
				: ListDirectConversationThreadsCommand({
						conversationId: space.conversationId,
						after: cursor,
					}),
		);
	}

	loadThread(threadId: string): Promise<CommandResult<void>> {
		return this.#bus.execute(GetThreadCommand({ threadId }));
	}

	startConversation(handles: readonly string[]): Promise<CommandResult<string>> {
		return this.#bus.execute(CreateDirectConversationCommand({ handles }));
	}

	async send(request: SendRequest): Promise<CommandResult<string>> {
		const { target, threadId, body, author } = request;
		let spaceId: string;
		switch (target.kind) {
			case "channel":
				spaceId = target.channelId;
				break;
			case "direct":
				spaceId = target.conversationId;
				break;
			case "self": {
				if (target.conversationId) {
					spaceId = target.conversationId;
					break;
				}
				const started = await this.startConversation([target.partnerHandle]);
				if (!started.ok) {
					return started;
				}
				spaceId = started.value;
				// The chat finds the new conversation (and shows the message on its way) once the list has it.
				await this.loadConversations();
			}
		}
		const input = { spaceId, body, author };
		const command: AnyCommand = threadId
			? ReplyToThreadCommand({ ...input, threadId })
			: target.kind === "channel"
				? PostMessageCommand({ ...input, threadId: null })
				: PostDirectMessageCommand({ ...input, threadId: null });
		const clientId = request.clientId ?? this.#newId();
		const result = (await this.#bus.execute(
			withIdempotencyKey(command, clientId),
		)) as CommandResult<string>;
		await this.#bus.execute(
			SettlePendingMessageCommand({
				clientId,
				result: result.ok
					? { ok: true, messageId: result.value }
					: { ok: false, failure: result.failure },
			}),
		);
		return result;
	}

	async discard(clientId: string): Promise<void> {
		await this.#bus.execute(DiscardPendingMessageCommand({ clientId }));
	}

	async changeDraft(scope: string, change: Partial<Draft>): Promise<void> {
		await this.#bus.execute(ChangeDraftCommand({ scope, change }));
	}

	async toggleThreadList(scope: string): Promise<void> {
		await this.#bus.execute(ToggleThreadListCommand(scope));
	}
}
