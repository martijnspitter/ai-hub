import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { MESSAGE_POSTED } from "@/features/channels";
import { messageActions } from "./actions/message.action";
import { createMessagesAdapter, MessagesAdapterToken } from "./adapters/messages.adapter";
import {
	DiscardPendingMessageCommand,
	discardPendingMessageHandler,
} from "./commands/discard-pending-message.command";
import {
	createPostDirectMessageHandler,
	PostDirectMessageCommand,
} from "./commands/post-direct-message.command";
import { createPostMessageHandler, PostMessageCommand } from "./commands/post-message.command";
import {
	createReplyToThreadHandler,
	ReplyToThreadCommand,
} from "./commands/reply-to-thread.command";
import { pendingMessageSettlers } from "./store/pending-message-settlers";
import { pendingMessagesReducer } from "./store/pending-messages.slice";

/** Wires the feature's adapter and command handlers into the app container and bus. */
function registerMessagesFeature(container: Container, bus: CommandBus): void {
	container.register(MessagesAdapterToken, (c) =>
		createMessagesAdapter(c.resolve(HubApiClientToken)),
	);
	const adapter = container.resolve(MessagesAdapterToken);
	bus
		.register(PostMessageCommand, createPostMessageHandler(adapter))
		.register(PostDirectMessageCommand, createPostDirectMessageHandler(adapter))
		.register(ReplyToThreadCommand, createReplyToThreadHandler(adapter))
		.register(DiscardPendingMessageCommand, discardPendingMessageHandler);
}

/** The feature, as `app/features.ts` lists it. */
export const messagesFeature = defineFeature({
	name: "messages",
	reducers: { pendingMessages: pendingMessagesReducer },
	// The pending message goes when its `message.posted` arrives.
	eventTypes: [MESSAGE_POSTED],
	actions: [...messageActions],
	settlers: pendingMessageSettlers,
	register: ({ container, bus }) => registerMessagesFeature(container, bus),
});
