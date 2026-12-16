import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import { CommandBusToken } from "@/core/commands/command-bus";
import { defineFeature } from "@/core/di/feature";
import { askActions } from "./actions/ask.action";
import { askContextActions } from "./actions/ask-context.action";
import { pendingAnswerActions } from "./actions/pending-answer.action";
import { AsksAdapterToken, createAsksAdapter } from "./adapters/asks.adapter";
import { createPendingAnswerTimers } from "./adapters/pending-answer-timers.adapter";
import { AnswerAskCommand, createAnswerAskHandler } from "./commands/answer-ask.command";
import {
	ChangeAskConfirmationCommand,
	changeAskConfirmationHandler,
} from "./commands/change-ask-confirmation.command";
import {
	ChangeAskContextCommand,
	changeAskContextHandler,
} from "./commands/change-ask-context.command";
import { ChangeAskNoteCommand, changeAskNoteHandler } from "./commands/change-ask-note.command";
import { GetAskCommand } from "./commands/get-ask.command";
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
import { AsksService, AsksServiceToken } from "./services/asks.service";
import { askAnswerNoteEventTypes, askAnswerNotesReducer } from "./store/ask-answer-notes.slice";
import { askConfirmationsReducer } from "./store/ask-confirmations.slice";
import { askContextsReducer } from "./store/ask-contexts.slice";
import { askNotesReducer } from "./store/ask-notes.slice";
import { askReadsReducer } from "./store/ask-reads.slice";
import { pendingAnswerEventTypes, pendingAnswersReducer } from "./store/pending-answers.slice";

/**
 * What the asks look like to the person answering (#621): the context an agent handed over (folded or open), the note
 * field and the answer buttons, and the note an answer came with (#734). Answering one (#292): the answer waits for its
 * undo window, then goes out as `answer_ask`; an answer that can't be undone waits for its confirmation, and the note
 * being written goes with the answer (#406). The asks themselves (the inbox items) are the inbox's.
 */
export const asksFeature = defineFeature({
	name: "asks",
	reducers: {
		askContexts: askContextsReducer,
		askReads: askReadsReducer,
		askAnswerNotes: askAnswerNotesReducer,
		pendingAnswers: pendingAnswersReducer,
		askConfirmations: askConfirmationsReducer,
		askNotes: askNotesReducer,
	},
	eventTypes: [...askAnswerNoteEventTypes, ...pendingAnswerEventTypes],
	actions: [...askContextActions, ...askActions, ...pendingAnswerActions],
	register: ({ bus, container }) => {
		container
			.register(AsksAdapterToken, (c) => createAsksAdapter(c.resolve(HubApiClientToken)))
			.register(AsksServiceToken, (c) => new AsksService(c.resolve(CommandBusToken)));
		const adapter = container.resolve(AsksAdapterToken);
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
			.register(GetAskCommand, GetAskCommand.handler(adapter))
			.register(ChangeAskContextCommand, changeAskContextHandler)
			.register(AnswerAskCommand, createAnswerAskHandler(adapter))
			.register(
				QueueAnswerAskCommand,
				createQueueAnswerAskHandler(timers, (a) => void send(a)),
			)
			.register(UndoAnswerAskCommand, createUndoAnswerAskHandler(timers))
			.register(SendAnswerAskNowCommand, createSendAnswerAskNowHandler(timers))
			.register(ChangeAskConfirmationCommand, changeAskConfirmationHandler)
			.register(ChangeAskNoteCommand, changeAskNoteHandler);
	},
});
