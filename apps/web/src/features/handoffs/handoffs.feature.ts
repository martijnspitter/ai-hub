import { defineCommandView } from "@/core/actions/command-view";
import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import { type CommandBus, CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { handoffActions } from "./actions/handoff.action";
import { createHandoffsAdapter, HandoffsAdapterToken } from "./adapters/handoffs.adapter";
import {
	ChangeHandoffDraftCommand,
	changeHandoffDraftHandler,
} from "./commands/change-handoff-draft.command";
import {
	CreateHandoffCommand,
	createCreateHandoffHandler,
} from "./commands/create-handoff.command";
import { createListAgentsHandler, ListAgentsCommand } from "./commands/list-agents.command";
import { HandoffsService, HandoffsServiceToken } from "./services/handoffs.service";
import { handoffsReducer } from "./store/handoffs.slice";
import { useHandoffAgentCommandView } from "./use-cases/use-handoff-agent-command-view.use-case";
import { HandoffAgentDetailView } from "./views/handoff-agent-detail.view";

/**
 * "Hand off a thread…" as a view of the command centre (#449): the agents of other people, filtered over name and
 * expertise as you type, their profile summary in the detail pane. `↵` opens the handoff form (a dialog) with the agent
 * set, `⌘K` offers the profile. Opened by `handoff.choose` from a channel's thread.
 */
export const handoffAgentCommandView = defineCommandView({
	id: "handoff.agent",
	title: "commandCentre.view.handoffAgent",
	placeholder: "handoffs.view.placeholder",
	source: "local",
	Detail: HandoffAgentDetailView,
	states: {
		empty: "handoffs.view.empty",
		loading: "handoffs.view.loading",
		failed: "handoffs.view.failed",
	},
	useItems: useHandoffAgentCommandView,
});

/** Wires the handoffs feature (asking another person's agent for work from a thread) into the app container and bus. */
function registerHandoffsFeature(container: Container, bus: CommandBus): void {
	container
		.register(HandoffsAdapterToken, (c) => createHandoffsAdapter(c.resolve(HubApiClientToken)))
		.register(HandoffsServiceToken, (c) => new HandoffsService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(HandoffsAdapterToken);
	bus.register(ListAgentsCommand, createListAgentsHandler(adapter));
	bus.register(CreateHandoffCommand, createCreateHandoffHandler(adapter));
	bus.register(ChangeHandoffDraftCommand, changeHandoffDraftHandler);
}

/** The feature, as `app/features.ts` lists it. */
export const handoffsFeature = defineFeature({
	name: "handoffs",
	reducers: { handoffs: handoffsReducer },
	actions: [...handoffActions],
	commandViews: [handoffAgentCommandView],
	register: ({ container, bus }) => registerHandoffsFeature(container, bus),
});
