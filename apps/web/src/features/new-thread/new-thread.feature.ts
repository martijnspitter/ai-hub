import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { newThreadActions } from "./actions/new-thread.action";
import {
	ChangeNewThreadCommand,
	changeNewThreadHandler,
} from "./commands/change-new-thread.command";
import { NewThreadService, NewThreadServiceToken } from "./services/new-thread.service";
import { newThreadReducer } from "./store/new-thread.slice";

/** Wires the New thread form (#769) into the app container and bus. */
function registerNewThreadFeature(container: Container, bus: CommandBus): void {
	container.register(
		NewThreadServiceToken,
		(c) => new NewThreadService(c.resolve(CommandBusToken)),
	);
	bus.register(ChangeNewThreadCommand, changeNewThreadHandler);
}

/**
 * The New thread form and the channel without a composer (#769): a channel is a list of threads, and a thread starts in
 * a form (a dialog) with a title, a first message or a command, the repo and "Ask my agent". The header's button, the
 * key `C` and the commands of `⌘K` while a channel is open open it.
 */
export const newThreadFeature = defineFeature({
	name: "new-thread",
	reducers: { newThread: newThreadReducer },
	actions: [...newThreadActions],
	register: ({ container, bus }) => registerNewThreadFeature(container, bus),
});
