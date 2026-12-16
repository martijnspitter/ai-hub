import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { inboxActions } from "./actions/inbox.action";
import { createInboxAdapter, InboxAdapterToken } from "./adapters/inbox.adapter";
import {
	CompleteInboxItemCommand,
	createCompleteInboxItemHandler,
} from "./commands/complete-inbox-item.command";
import { ListInboxCommand } from "./commands/list-inbox.command";
import {
	createMarkThreadReadHandler,
	MarkThreadReadCommand,
} from "./commands/mark-thread-read.command";
import { InboxService, InboxServiceToken } from "./services/inbox.service";
import { inboxReducer } from "./store/inbox.slice";
import { inboxEventTypes } from "./store/inbox-events";

/** Wires the feature's adapter, service and command handlers into the app container and bus. */
function registerInboxFeature(container: Container, bus: CommandBus): void {
	container
		.register(InboxAdapterToken, (c) => createInboxAdapter(c.resolve(HubApiClientToken)))
		.register(InboxServiceToken, (c) => new InboxService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(InboxAdapterToken);
	bus
		.register(ListInboxCommand, ListInboxCommand.handler(adapter))
		.register(CompleteInboxItemCommand, createCompleteInboxItemHandler(adapter))
		.register(MarkThreadReadCommand, createMarkThreadReadHandler(adapter));
}

/** The feature, as `app/features.ts` lists it. */
export const inboxFeature = defineFeature({
	name: "inbox",
	reducers: {
		inbox: inboxReducer,
	},
	eventTypes: inboxEventTypes,
	actions: [...inboxActions],
	register: ({ container, bus }) => registerInboxFeature(container, bus),
});
