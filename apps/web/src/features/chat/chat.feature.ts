import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { ChatAdapterToken, createChatAdapter } from "./adapters/chat.adapter";
import {
	createDraftStorageAdapter,
	DraftStorageAdapterToken,
} from "./adapters/draft-storage.adapter";
import { ChangeDraftCommand, createChangeDraftHandler } from "./commands/change-draft.command";
import {
	CreateDirectConversationCommand,
	createCreateDirectConversationHandler,
} from "./commands/create-direct-conversation.command";
import {
	DiscardPendingMessageCommand,
	discardPendingMessageHandler,
} from "./commands/discard-pending-message.command";
import {
	createListDirectConversationThreadsHandler,
	ListDirectConversationThreadsCommand,
} from "./commands/list-direct-conversation-threads.command";
import {
	createListDirectConversationsHandler,
	ListDirectConversationsCommand,
} from "./commands/list-direct-conversations.command";
import { createListUsersHandler, ListUsersCommand } from "./commands/list-users.command";
import {
	createPostDirectMessageHandler,
	PostDirectMessageCommand,
} from "./commands/post-direct-message.command";
import { createPostMessageHandler, PostMessageCommand } from "./commands/post-message.command";
import {
	createReplyToThreadHandler,
	ReplyToThreadCommand,
} from "./commands/reply-to-thread.command";
import { createRestoreDraftHandler, RestoreDraftCommand } from "./commands/restore-draft.command";
import { StartMentionCommand, startMentionHandler } from "./commands/start-mention.command";
import {
	ToggleThreadListCommand,
	toggleThreadListHandler,
} from "./commands/toggle-thread-list.command";
import { ChatService, ChatServiceToken } from "./services/chat.service";

/** Wires the feature's adapter, service and command handlers into the app container and bus. */
export function registerChatFeature(container: Container, bus: CommandBus): void {
	container
		.register(ChatAdapterToken, (c) => createChatAdapter(c.resolve(HubApiClientToken)))
		.register(DraftStorageAdapterToken, () => createDraftStorageAdapter())
		.register(ChatServiceToken, (c) => new ChatService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(ChatAdapterToken);
	const drafts = container.resolve(DraftStorageAdapterToken);
	bus
		.register(ListDirectConversationsCommand, createListDirectConversationsHandler(adapter))
		.register(CreateDirectConversationCommand, createCreateDirectConversationHandler(adapter))
		.register(
			ListDirectConversationThreadsCommand,
			createListDirectConversationThreadsHandler(adapter),
		)
		.register(PostMessageCommand, createPostMessageHandler(adapter))
		.register(PostDirectMessageCommand, createPostDirectMessageHandler(adapter))
		.register(ReplyToThreadCommand, createReplyToThreadHandler(adapter))
		.register(ListUsersCommand, createListUsersHandler(adapter))
		.register(DiscardPendingMessageCommand, discardPendingMessageHandler)
		.register(ChangeDraftCommand, createChangeDraftHandler(drafts))
		.register(StartMentionCommand, startMentionHandler)
		.register(RestoreDraftCommand, createRestoreDraftHandler(drafts))
		.register(ToggleThreadListCommand, toggleThreadListHandler);
}
