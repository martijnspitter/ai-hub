import { defineCommandView } from "@/core/actions/command-view";
import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import { ThenOpenRegistryToken } from "@/core/commands/then-open";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { paths } from "@/shared/lib/paths";
import { channelListActions } from "./actions/channel-list.action";
import { composerActions } from "./actions/composer.action";
import { messageActions } from "./actions/message.action";
import { threadActions } from "./actions/thread.action";
import { ChatAdapterToken, createChatAdapter } from "./adapters/chat.adapter";
import {
	createDraftStorageAdapter,
	DraftStorageAdapterToken,
} from "./adapters/draft-storage.adapter";
import { AppendToDraftCommand, appendToDraftHandler } from "./commands/append-to-draft.command";
import { ChangeDraftCommand, createChangeDraftHandler } from "./commands/change-draft.command";
import {
	CreateDirectConversationCommand,
	createCreateDirectConversationHandler,
} from "./commands/create-direct-conversation.command";
import {
	DiscardPendingMessageCommand,
	discardPendingMessageHandler,
} from "./commands/discard-pending-message.command";
import { ListDirectConversationThreadsCommand } from "./commands/list-direct-conversation-threads.command";
import { ListDirectConversationsCommand } from "./commands/list-direct-conversations.command";
import { ListUsersCommand } from "./commands/list-users.command";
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
import {
	ToggleThreadListCommand,
	toggleThreadListHandler,
} from "./commands/toggle-thread-list.command";
import { channelsWhereAll } from "./services/channels-view.mapper";
import { ChatService, ChatServiceToken } from "./services/chat.service";
import { directWhereAll } from "./services/direct-view.mapper";
import { chatEventTypes } from "./store/chat-events";
import { conversationsReducer } from "./store/conversations.slice";
import { draftsReducer } from "./store/drafts.slice";
import { hiddenThreadListsReducer } from "./store/hidden-thread-lists.slice";
import { pendingMessageSettlers } from "./store/pending-message-settlers";
import { pendingMessagesReducer } from "./store/pending-messages.slice";
import { peopleReducer } from "./store/people.slice";
import { useChannelsCommandView } from "./use-cases/use-channels-command-view.use-case";
import { useDirectCommandView } from "./use-cases/use-direct-command-view.use-case";
import { ChannelDetailView } from "./views/channel-detail.view";
import { DirectDetailView } from "./views/direct-detail.view";

/** Wires the feature's adapter, service and command handlers into the app container and bus. */
/**
 * "Start a direct conversation" as a view of the command centre (#447): the people and agents you can talk to,
 * filtered as you type, a People / Agents dropdown, and the conversation so far in the detail pane. `g d` and the
 * root row open it; `↵` starts (or continues) the conversation and opens it.
 */
const directCommandView = defineCommandView({
	id: "chat.direct",
	resumable: true,
	title: "commandCentre.view.direct",
	placeholder: "chat.direct.placeholder",
	source: "local",
	accessory: { label: "chat.direct.where.label", defaultOption: directWhereAll },
	Detail: DirectDetailView,
	states: {
		empty: "chat.direct.empty",
		loading: "chat.direct.loading",
		failed: "chat.direct.failed",
	},
	useItems: useDirectCommandView,
});

/**
 * Browse, join or create channels as a view of the command centre (#448): every channel you may see, filtered as you
 * type, an All / Joined / Not joined dropdown, the topic and latest threads in the detail pane. `g c`, the root row and
 * the sidebar's "+" open it; `↵` opens (joining first when you are not in), `⌘↵` only joins, and when nothing matches the
 * one row creates the channel the typed text names.
 */
const channelsCommandView = defineCommandView({
	id: "chat.channels",
	resumable: true,
	title: "commandCentre.view.channels",
	placeholder: "channels.view.placeholder",
	source: "local",
	accessory: { label: "channels.view.where.label", defaultOption: channelsWhereAll },
	Detail: ChannelDetailView,
	states: {
		empty: "channels.view.empty",
		loading: "channels.view.loading",
		failed: "channels.view.failed",
	},
	useItems: useChannelsCommandView,
});

function registerChatFeature(container: Container, bus: CommandBus): void {
	container
		.register(ChatAdapterToken, (c) => createChatAdapter(c.resolve(HubApiClientToken)))
		.register(DraftStorageAdapterToken, () => createDraftStorageAdapter())
		.register(ChatServiceToken, (c) => new ChatService(c.resolve(CommandBusToken)));
	container
		.resolve(ThenOpenRegistryToken)
		.register(CreateDirectConversationCommand, (_, id) => paths.conversation(id))
		// A new thread started from the New thread form (#769) opens at once, found by its id alone.
		.register(PostMessageCommand, (_, messageId) => paths.thread(messageId));
	const adapter = container.resolve(ChatAdapterToken);
	const drafts = container.resolve(DraftStorageAdapterToken);
	bus
		.register(ListDirectConversationsCommand, ListDirectConversationsCommand.handler(adapter))
		.register(CreateDirectConversationCommand, createCreateDirectConversationHandler(adapter))
		.register(
			ListDirectConversationThreadsCommand,
			ListDirectConversationThreadsCommand.handler(adapter),
		)
		.register(PostMessageCommand, createPostMessageHandler(adapter))
		.register(PostDirectMessageCommand, createPostDirectMessageHandler(adapter))
		.register(ReplyToThreadCommand, createReplyToThreadHandler(adapter))
		.register(ListUsersCommand, ListUsersCommand.handler(adapter))
		.register(DiscardPendingMessageCommand, discardPendingMessageHandler)
		.register(ChangeDraftCommand, createChangeDraftHandler(drafts))
		.register(AppendToDraftCommand, appendToDraftHandler)
		.register(RestoreDraftCommand, createRestoreDraftHandler(drafts))
		.register(ToggleThreadListCommand, toggleThreadListHandler);
}

/** The feature, as `app/features.ts` lists it. */
export const chatFeature = defineFeature({
	name: "chat",
	reducers: {
		conversations: conversationsReducer,
		people: peopleReducer,
		pendingMessages: pendingMessagesReducer,
		drafts: draftsReducer,
		hiddenThreadLists: hiddenThreadListsReducer,
	},
	eventTypes: chatEventTypes,
	actions: [...composerActions, ...messageActions, ...threadActions, ...channelListActions],
	commandViews: [channelsCommandView, directCommandView],
	settlers: pendingMessageSettlers,
	register: ({ container, bus }) => registerChatFeature(container, bus),
});
