import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { ThenOpenRegistryToken } from "@/core/commands/then-open";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { paths } from "@/shared/lib/paths";
import { conversationActions } from "./actions/conversation.action";
import {
	createDirectConversationsAdapter,
	DirectConversationsAdapterToken,
} from "./adapters/direct-conversations.adapter";
import {
	CreateDirectConversationCommand,
	createCreateDirectConversationHandler,
} from "./commands/create-direct-conversation.command";
import { ListDirectConversationThreadsCommand } from "./commands/list-direct-conversation-threads.command";
import { ListDirectConversationsCommand } from "./commands/list-direct-conversations.command";
import { conversationEventTypes } from "./store/conversation-events";
import { conversationsReducer } from "./store/conversations.slice";

/** Wires the feature's adapter and command handlers into the app container and bus. */
function registerDirectConversationsFeature(container: Container, bus: CommandBus): void {
	container.register(DirectConversationsAdapterToken, (c) =>
		createDirectConversationsAdapter(c.resolve(HubApiClientToken)),
	);
	container
		.resolve(ThenOpenRegistryToken)
		.register(CreateDirectConversationCommand, (_, id) => paths.conversation(id));
	const adapter = container.resolve(DirectConversationsAdapterToken);
	bus
		.register(ListDirectConversationsCommand, ListDirectConversationsCommand.handler(adapter))
		.register(CreateDirectConversationCommand, createCreateDirectConversationHandler(adapter))
		.register(
			ListDirectConversationThreadsCommand,
			ListDirectConversationThreadsCommand.handler(adapter),
		);
}

/** The feature, as `app/features.ts` lists it. */
export const directConversationsFeature = defineFeature({
	name: "direct-conversations",
	reducers: { conversations: conversationsReducer },
	eventTypes: conversationEventTypes,
	actions: [...conversationActions],
	register: ({ container, bus }) => registerDirectConversationsFeature(container, bus),
});
