import { defineFeature } from "@/core/di/feature";
import { askContextActions } from "./actions/ask-context.action";
import {
	ChangeAskContextCommand,
	changeAskContextHandler,
} from "./commands/change-ask-context.command";
import { askContextsReducer } from "./store/ask-contexts.slice";

/**
 * What the asks look like to the person answering (#621): the context an agent handed over (folded or open), the note
 * field and the answer buttons. The asks themselves (the inbox items, the answers) are the inbox's.
 */
export const asksFeature = defineFeature({
	name: "asks",
	reducers: { askContexts: askContextsReducer },
	actions: [...askContextActions],
	register: ({ bus }) => {
		bus.register(ChangeAskContextCommand, changeAskContextHandler);
	},
});
