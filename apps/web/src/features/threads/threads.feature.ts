import type { CommandBus } from "@/core/commands/command-bus";
import { defineFeature } from "@/core/di/feature";
import { threadActions } from "./actions/thread.action";
import {
	ToggleThreadListCommand,
	toggleThreadListHandler,
} from "./commands/toggle-thread-list.command";
import { hiddenThreadListsReducer } from "./store/hidden-thread-lists.slice";

/** Wires the feature's command handler into the bus. */
function registerThreadsFeature(bus: CommandBus): void {
	bus.register(ToggleThreadListCommand, toggleThreadListHandler);
}

/** The feature, as `app/features.ts` lists it. */
export const threadsFeature = defineFeature({
	name: "threads",
	reducers: { hiddenThreadLists: hiddenThreadListsReducer },
	actions: [...threadActions],
	register: ({ bus }) => registerThreadsFeature(bus),
});
