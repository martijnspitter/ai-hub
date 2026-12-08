import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { askActions } from "./actions/ask.action";
import { inboxActions } from "./actions/inbox.action";
import { createInboxAdapter, InboxAdapterToken } from "./adapters/inbox.adapter";
import { createPendingAnswerTimers } from "./adapters/pending-answer-timers.adapter";
import { AnswerAskCommand, createAnswerAskHandler } from "./commands/answer-ask.command";
import {
	ChangeAskConfirmationCommand,
	changeAskConfirmationHandler,
} from "./commands/change-ask-confirmation.command";
import { ChangeAskNoteCommand, changeAskNoteHandler } from "./commands/change-ask-note.command";
import {
	CompleteInboxItemCommand,
	createCompleteInboxItemHandler,
} from "./commands/complete-inbox-item.command";
import { createListInboxHandler, ListInboxCommand } from "./commands/list-inbox.command";
import {
	createMarkThreadReadHandler,
	MarkThreadReadCommand,
} from "./commands/mark-thread-read.command";
import {
	createQueueAnswerAskHandler,
	QueueAnswerAskCommand,
} from "./commands/queue-answer-ask.command";
import {
	createSendAnswerAskNowHandler,
	SendAnswerAskNowCommand,
} from "./commands/send-answer-ask-now.command";
import {
	createUndoAnswerAskHandler,
	UndoAnswerAskCommand,
} from "./commands/undo-answer-ask.command";
import { InboxService, InboxServiceToken } from "./services/inbox.service";
import { askConfirmationsReducer } from "./store/ask-confirmations.slice";
import { askNotesReducer } from "./store/ask-notes.slice";
import { inboxReducer } from "./store/inbox.slice";
import { inboxEventTypes } from "./store/inbox-events";
import { pendingAnswersReducer } from "./store/pending-answers.slice";

/** Wires the feature's adapter, service and command handlers into the app container and bus. */
function registerInboxFeature(container: Container, bus: CommandBus): void {
	container
		.register(InboxAdapterToken, (c) => createInboxAdapter(c.resolve(HubApiClientToken)))
		.register(InboxServiceToken, (c) => new InboxService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(InboxAdapterToken);
	const timers = createPendingAnswerTimers();
	// An answer's undo window ended (#292): send it; when that fails the ask is given back to be answered again.
	const send = async (answer: {
		itemId: string | null;
		askId: string;
		answer: string;
		note?: string;
	}) => {
		const result = await bus.execute(AnswerAskCommand(answer));
		if (!result.ok) {
			await bus.execute(UndoAnswerAskCommand({ askId: answer.askId }));
		}
	};
	bus
		.register(ListInboxCommand, createListInboxHandler(adapter))
		.register(CompleteInboxItemCommand, createCompleteInboxItemHandler(adapter))
		.register(MarkThreadReadCommand, createMarkThreadReadHandler(adapter))
		.register(AnswerAskCommand, createAnswerAskHandler(adapter))
		.register(
			QueueAnswerAskCommand,
			createQueueAnswerAskHandler(timers, (a) => void send(a)),
		)
		.register(UndoAnswerAskCommand, createUndoAnswerAskHandler(timers))
		.register(SendAnswerAskNowCommand, createSendAnswerAskNowHandler(timers))
		.register(ChangeAskConfirmationCommand, changeAskConfirmationHandler)
		.register(ChangeAskNoteCommand, changeAskNoteHandler);
}

/** The feature, as `app/features.ts` lists it. */
export const inboxFeature = defineFeature({
	name: "inbox",
	reducers: {
		inbox: inboxReducer,
		askConfirmations: askConfirmationsReducer,
		askNotes: askNotesReducer,
		pendingAnswers: pendingAnswersReducer,
	},
	eventTypes: inboxEventTypes,
	actions: [...inboxActions, ...askActions],
	register: ({ container, bus }) => registerInboxFeature(container, bus),
});
