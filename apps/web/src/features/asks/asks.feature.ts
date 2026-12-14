import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import { CommandBusToken } from "@/core/commands/command-bus";
import { defineFeature } from "@/core/di/feature";
import { askContextActions } from "./actions/ask-context.action";
import { AsksAdapterToken, createAsksAdapter } from "./adapters/asks.adapter";
import {
	ChangeAskContextCommand,
	changeAskContextHandler,
} from "./commands/change-ask-context.command";
import { GetAskCommand } from "./commands/get-ask.command";
import { AsksService, AsksServiceToken } from "./services/asks.service";
import { askAnswerNoteEventTypes, askAnswerNotesReducer } from "./store/ask-answer-notes.slice";
import { askContextsReducer } from "./store/ask-contexts.slice";
import { askReadsReducer } from "./store/ask-reads.slice";

/**
 * What the asks look like to the person answering (#621): the context an agent handed over (folded or open), the note
 * field and the answer buttons, and the note an answer came with (#734). The asks themselves (the inbox items, the
 * answers) are the inbox's.
 */
export const asksFeature = defineFeature({
	name: "asks",
	reducers: {
		askContexts: askContextsReducer,
		askReads: askReadsReducer,
		askAnswerNotes: askAnswerNotesReducer,
	},
	eventTypes: askAnswerNoteEventTypes,
	actions: [...askContextActions],
	register: ({ bus, container }) => {
		container
			.register(AsksAdapterToken, (c) => createAsksAdapter(c.resolve(HubApiClientToken)))
			.register(AsksServiceToken, (c) => new AsksService(c.resolve(CommandBusToken)));
		bus.register(GetAskCommand, GetAskCommand.handler(container.resolve(AsksAdapterToken)));
		bus.register(ChangeAskContextCommand, changeAskContextHandler);
	},
});
