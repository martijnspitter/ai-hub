import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { scheduledMessagesActions } from "./actions/scheduled-messages.action";
import {
	createScheduledMessagesAdapter,
	ScheduledMessagesAdapterToken,
} from "./adapters/scheduled-messages.adapter";
import {
	CancelScheduledMessageCommand,
	createCancelScheduledMessageHandler,
} from "./commands/cancel-scheduled-message.command";
import {
	ChangeScheduleDraftCommand,
	changeScheduleDraftHandler,
} from "./commands/change-schedule-draft.command";
import {
	ChangeScheduledCancellationCommand,
	changeScheduledCancellationHandler,
} from "./commands/change-scheduled-cancellation.command";
import {
	createEditScheduledMessageHandler,
	EditScheduledMessageCommand,
} from "./commands/edit-scheduled-message.command";
import { ListScheduledMessagesCommand } from "./commands/list-scheduled-messages.command";
import {
	createSendScheduledMessageNowHandler,
	SendScheduledMessageNowCommand,
} from "./commands/send-scheduled-message-now.command";
import {
	ScheduledMessagesService,
	ScheduledMessagesServiceToken,
} from "./services/scheduled-messages.service";
import { scheduleDraftsReducer } from "./store/schedule-drafts.slice";
import { scheduledCancellationsReducer } from "./store/scheduled-cancellations.slice";
import { scheduledMessagesEventTypes } from "./store/scheduled-events";
import { scheduledMessagesReducer } from "./store/scheduled-messages.slice";

/** Wires the feature's adapter, service and command handlers into the app container and bus. */
function registerScheduledMessagesFeature(container: Container, bus: CommandBus): void {
	container
		.register(ScheduledMessagesAdapterToken, (c) =>
			createScheduledMessagesAdapter(c.resolve(HubApiClientToken)),
		)
		.register(
			ScheduledMessagesServiceToken,
			(c) => new ScheduledMessagesService(c.resolve(CommandBusToken)),
		);
	const adapter = container.resolve(ScheduledMessagesAdapterToken);
	bus
		.register(ListScheduledMessagesCommand, ListScheduledMessagesCommand.handler(adapter))
		.register(EditScheduledMessageCommand, createEditScheduledMessageHandler(adapter))
		.register(CancelScheduledMessageCommand, createCancelScheduledMessageHandler(adapter))
		.register(SendScheduledMessageNowCommand, createSendScheduledMessageNowHandler(adapter))
		.register(ChangeScheduleDraftCommand, changeScheduleDraftHandler)
		.register(ChangeScheduledCancellationCommand, changeScheduledCancellationHandler);
}

/**
 * Send later (#309): a message written now and posted by the hub later, as you. The composer's "Send later" and its time
 * picker, the "Scheduled (n)" line under a composer and the sidebar's row while something is scheduled; the Scheduled
 * list itself is `features/scheduled-list`. Holding a message is the messages feature's `post_message`, `post_direct_message` and
 * `reply_to_thread` with a `sendAt`; what is held arrives as events on your own stream.
 */
export const scheduledMessagesFeature = defineFeature({
	name: "scheduled-messages",
	reducers: {
		scheduledMessages: scheduledMessagesReducer,
		scheduleDrafts: scheduleDraftsReducer,
		scheduledCancellations: scheduledCancellationsReducer,
	},
	eventTypes: scheduledMessagesEventTypes,
	actions: [...scheduledMessagesActions],
	register: ({ container, bus }) => registerScheduledMessagesFeature(container, bus),
});
