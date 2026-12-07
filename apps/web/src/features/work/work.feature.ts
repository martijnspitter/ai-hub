import { defineCommandView } from "@/core/actions/command-view";
import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { subAgentActions } from "./actions/sub-agent.action";
import { workSessionActions } from "./actions/work-session.action";
import { createWorkAdapter, WorkAdapterToken } from "./adapters/work.adapter";
import {
	ChangeStopConfirmationCommand,
	changeStopConfirmationHandler,
} from "./commands/change-stop-confirmation.command";
import {
	createGetWorkStatusHandler,
	GetWorkStatusCommand,
} from "./commands/get-work-status.command";
import { createStopSubAgentHandler, StopSubAgentCommand } from "./commands/stop-sub-agent.command";
import {
	createStopThreadSessionHandler,
	StopThreadSessionCommand,
} from "./commands/stop-thread-session.command";
import { WorkService, WorkServiceToken } from "./services/work.service";
import { workReducer } from "./store/work.slice";
import { workEventTypes } from "./store/work-events";
import { useSessionsToStopCommandView } from "./use-cases/use-sessions-to-stop-command-view.use-case";
import { useSubAgentsToStopCommandView } from "./use-cases/use-sub-agents-to-stop-command-view.use-case";
import { SessionStopDetailView, SubAgentStopDetailView } from "./views/stop-detail.view";

/**
 * "Stop a session…" as a view of the command centre (#450): your agent's open sessions, from the work store. `↵` asks
 * to confirm in a dialog, then stops it; `⌘K` opens the thread.
 */
export const sessionsToStopCommandView = defineCommandView({
	id: "work.sessionsToStop",
	title: "commandCentre.view.sessionsToStop",
	placeholder: "work.stopView.sessionPlaceholder",
	source: "local",
	Detail: SessionStopDetailView,
	states: {
		empty: "work.stopView.sessionEmpty",
		loading: "work.stopView.loading",
		failed: "work.stopView.failed",
	},
	useItems: useSessionsToStopCommandView,
});

/** "Stop a sub-agent…" (#450): the sub-agents of your swarms at work; `↵` asks to confirm; `⌘K` opens the swarm. */
export const subAgentsToStopCommandView = defineCommandView({
	id: "work.subAgentsToStop",
	title: "commandCentre.view.subAgentsToStop",
	placeholder: "work.stopView.subAgentPlaceholder",
	source: "local",
	Detail: SubAgentStopDetailView,
	states: {
		empty: "work.stopView.subAgentEmpty",
		loading: "work.stopView.loading",
		failed: "work.stopView.failed",
	},
	useItems: useSubAgentsToStopCommandView,
});

/** Wires the work feature (work in progress at a glance, #176) into the app container and bus. */
function registerWorkFeature(container: Container, bus: CommandBus): void {
	container
		.register(WorkAdapterToken, (c) => createWorkAdapter(c.resolve(HubApiClientToken)))
		.register(WorkServiceToken, (c) => new WorkService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(WorkAdapterToken);
	bus.register(GetWorkStatusCommand, createGetWorkStatusHandler(adapter));
	bus.register(StopThreadSessionCommand, createStopThreadSessionHandler(adapter));
	bus.register(StopSubAgentCommand, createStopSubAgentHandler(adapter));
	bus.register(ChangeStopConfirmationCommand, changeStopConfirmationHandler);
}

/** The feature, as `app/features.ts` lists it. */
export const workFeature = defineFeature({
	name: "work",
	reducers: { work: workReducer },
	eventTypes: workEventTypes,
	actions: [...subAgentActions, ...workSessionActions],
	commandViews: [sessionsToStopCommandView, subAgentsToStopCommandView],
	register: ({ container, bus }) => registerWorkFeature(container, bus),
});
