import { defineCommandView } from "@/core/actions/command-view";
import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { threadLifecycleActions } from "./actions/thread-lifecycle.action";
import {
	createThreadLifecycleAdapter,
	ThreadLifecycleAdapterToken,
} from "./adapters/thread-lifecycle.adapter";
import {
	ArchiveThreadCommand,
	createArchiveThreadHandler,
} from "./commands/archive-thread.command";
import {
	ChangeCloseConfirmationCommand,
	changeCloseConfirmationHandler,
} from "./commands/change-close-confirmation.command";
import { CloseThreadCommand, createCloseThreadHandler } from "./commands/close-thread.command";
import { closeConfirmViewId } from "./services/close-confirmation.mapper";
import {
	closeConfirmationEventTypes,
	closeConfirmationsReducer,
} from "./store/close-confirmations.slice";
import { useCloseConfirmCommandView } from "./use-cases/use-close-confirm-command-view.use-case";
import { CloseConfirmDetailView } from "./views/close-confirm-detail.view";

/**
 * "Close anyway?" as a view of the command centre (#584): closing or archiving from `⌘K` was refused because questions
 * for you are still open. `↵` closes (or archives) anyway, the other row keeps the thread as it is.
 */
const closeConfirmCommandView = defineCommandView({
	id: closeConfirmViewId,
	title: "commandCentre.view.closeConfirm",
	placeholder: "threadLifecycle.view.placeholder",
	source: "local",
	Detail: CloseConfirmDetailView,
	states: {
		empty: "threadLifecycle.view.empty",
		loading: "threadLifecycle.view.loading",
		failed: "threadLifecycle.view.failed",
	},
	useItems: useCloseConfirmCommandView,
});

function registerThreadLifecycleFeature(container: Container, bus: CommandBus): void {
	container.register(ThreadLifecycleAdapterToken, (c) =>
		createThreadLifecycleAdapter(c.resolve(HubApiClientToken)),
	);
	const adapter = container.resolve(ThreadLifecycleAdapterToken);
	bus
		.register(CloseThreadCommand, createCloseThreadHandler(adapter))
		.register(ArchiveThreadCommand, createArchiveThreadHandler(adapter))
		.register(ChangeCloseConfirmationCommand, changeCloseConfirmationHandler);
}

/** The feature, as `app/features.ts` lists it. */
export const threadLifecycleFeature = defineFeature({
	name: "thread-lifecycle",
	reducers: { closeConfirmations: closeConfirmationsReducer },
	eventTypes: closeConfirmationEventTypes,
	actions: [...threadLifecycleActions],
	commandViews: [closeConfirmCommandView],
	register: ({ container, bus }) => registerThreadLifecycleFeature(container, bus),
});
