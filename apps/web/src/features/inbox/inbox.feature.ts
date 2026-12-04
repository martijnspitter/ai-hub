import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { createInboxAdapter, InboxAdapterToken } from "./adapters/inbox.adapter";
import { AnswerAskCommand, createAnswerAskHandler } from "./commands/answer-ask.command";
import {
	ChangeAskConfirmationCommand,
	changeAskConfirmationHandler,
} from "./commands/change-ask-confirmation.command";
import {
	CompleteInboxItemCommand,
	createCompleteInboxItemHandler,
} from "./commands/complete-inbox-item.command";
import { createListInboxHandler, ListInboxCommand } from "./commands/list-inbox.command";
import {
	createMarkThreadReadHandler,
	MarkThreadReadCommand,
} from "./commands/mark-thread-read.command";
import { InboxService, InboxServiceToken } from "./services/inbox.service";

/** Wires the feature's adapter, service and command handlers into the app container and bus. */
export function registerInboxFeature(container: Container, bus: CommandBus): void {
	container
		.register(InboxAdapterToken, (c) => createInboxAdapter(c.resolve(HubApiClientToken)))
		.register(InboxServiceToken, (c) => new InboxService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(InboxAdapterToken);
	bus
		.register(ListInboxCommand, createListInboxHandler(adapter))
		.register(CompleteInboxItemCommand, createCompleteInboxItemHandler(adapter))
		.register(MarkThreadReadCommand, createMarkThreadReadHandler(adapter))
		.register(AnswerAskCommand, createAnswerAskHandler(adapter))
		.register(ChangeAskConfirmationCommand, changeAskConfirmationHandler);
}
