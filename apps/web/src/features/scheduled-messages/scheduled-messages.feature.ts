import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { scheduledMessagesActions } from "./actions/scheduled-messages.action";
import { scheduledMessagesAvailable } from "./adapters/availability.adapter";
import { createInMemoryScheduledMessagesAdapter } from "./adapters/in-memory-scheduled-messages.adapter";
import { ScheduledMessagesAdapterToken } from "./adapters/scheduled-messages.adapter";
import {
	CancelScheduledMessageCommand,
	createCancelScheduledMessageHandler,
} from "./commands/cancel-scheduled-message.command";
import {
	ChangeScheduleDraftCommand,
	changeScheduleDraftHandler,
} from "./commands/change-schedule-draft.command";
import {
	createEditScheduledMessageHandler,
	EditScheduledMessageCommand,
} from "./commands/edit-scheduled-message.command";
import { ListScheduledMessagesCommand } from "./commands/list-scheduled-messages.command";
import {
	createScheduleMessageHandler,
	ScheduleMessageCommand,
} from "./commands/schedule-message.command";
import {
	createSendScheduledMessageNowHandler,
	SendScheduledMessageNowCommand,
} from "./commands/send-scheduled-message-now.command";
import {
	ScheduledMessagesService,
	ScheduledMessagesServiceToken,
} from "./services/scheduled-messages.service";
import { scheduleDraftsReducer } from "./store/schedule-drafts.slice";
import { scheduledMessagesReducer } from "./store/scheduled-messages.slice";

/** Wires the feature's adapter, service and command handlers into the app container and bus. */
function registerScheduledMessagesFeature(container: Container, bus: CommandBus): void {
	// The hub's API for scheduled messages is not wired yet: until it is, the adapter keeps them in this tab (#309).
	container
		.register(ScheduledMessagesAdapterToken, () => createInMemoryScheduledMessagesAdapter())
		.register(
			ScheduledMessagesServiceToken,
			(c) => new ScheduledMessagesService(c.resolve(CommandBusToken)),
		);
	const adapter = container.resolve(ScheduledMessagesAdapterToken);
	bus
		.register(ListScheduledMessagesCommand, ListScheduledMessagesCommand.handler(adapter))
		.register(ScheduleMessageCommand, createScheduleMessageHandler(adapter))
		.register(EditScheduledMessageCommand, createEditScheduledMessageHandler(adapter))
		.register(CancelScheduledMessageCommand, createCancelScheduledMessageHandler(adapter))
		.register(SendScheduledMessageNowCommand, createSendScheduledMessageNowHandler(adapter))
		.register(ChangeScheduleDraftCommand, changeScheduleDraftHandler);
}

/**
 * Send later (#309): a message written now and posted by the hub later, as you. The composer's "Send later" and its time
 * picker, the Scheduled list (`/scheduled`, the sidebar's row under the inbox while something is scheduled) and the
 * "Scheduled (n)" line under a composer. The web part that needs no API: the commands run against an in-memory adapter
 * and the actions are only offered where `scheduledMessagesAvailable`, until the API is wired.
 */
export const scheduledMessagesFeature = defineFeature({
	name: "scheduled-messages",
	reducers: { scheduledMessages: scheduledMessagesReducer, scheduleDrafts: scheduleDraftsReducer },
	actions: scheduledMessagesAvailable ? [...scheduledMessagesActions] : [],
	register: ({ container, bus }) => registerScheduledMessagesFeature(container, bus),
});
